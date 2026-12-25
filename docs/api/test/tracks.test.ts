import { readFileSync } from "node:fs";
import { parse } from "yaml";
import { describe, expect, it } from "vitest";

const doc = parse(readFileSync("docs/api/openapi.yaml", "utf8")) as any;
const schemas = doc.components.schemas;

const SURFACE: Record<string, Record<string, string>> = {
  "/tracks": { get: "listTrackEntries", post: "createTrackEntry" },
  "/tracks/{id}": {
    get: "getTrackEntry",
    put: "replaceTrackEntry",
    delete: "deleteTrackEntry",
  },
};

const STATUSES: Record<string, string[]> = {
  listTrackEntries: ["200", "400", "401", "405", "429", "500"],
  createTrackEntry: [
    "201",
    "400",
    "401",
    "403",
    "404",
    "405",
    "409",
    "413",
    "422",
    "429",
    "500",
  ],
  getTrackEntry: ["200", "400", "401", "404", "405", "429", "500"],
  replaceTrackEntry: [
    "200",
    "400",
    "401",
    "403",
    "404",
    "405",
    "409",
    "412",
    "413",
    "422",
    "428",
    "429",
    "500",
  ],
  deleteTrackEntry: [
    "200",
    "400",
    "401",
    "403",
    "404",
    "405",
    "409",
    "412",
    "413",
    "428",
    "429",
    "500",
  ],
};

const HTTP_METHODS = ["get", "put", "post", "patch", "delete", "head"];

const operations = () =>
  Object.entries(SURFACE).flatMap(([path, methods]) =>
    Object.entries(methods).map(
      ([method, id]) => [method, id, doc.paths[path][method]] as const,
    ),
  );

const refs = (operation: any) =>
  (operation.parameters ?? []).map((p: any) => p.$ref);

const errorCodes = (operation: any, status: string) => {
  const response = operation.responses[status].$ref
    .split("/")
    .slice(1)
    .reduce((node: any, key: string) => node[key], doc);
  return [...String(response.description).matchAll(/`([a-z_]+)`/g)].map(
    (match) => match[1],
  );
};

describe("tracks surface", () => {
  it("declares exactly the five owner operations", () => {
    const declared = Object.keys(doc.paths).filter((p) =>
      p.startsWith("/tracks"),
    );
    expect(declared.sort()).toEqual(Object.keys(SURFACE).sort());
    for (const [path, methods] of Object.entries(SURFACE)) {
      const methodsDeclared = Object.keys(doc.paths[path]).filter((k) =>
        HTTP_METHODS.includes(k),
      );
      expect(methodsDeclared.sort(), path).toEqual(Object.keys(methods).sort());
    }
    for (const [, id, operation] of operations()) {
      expect(operation.operationId).toBe(id);
      expect(operation.tags, id).toEqual(["tracks"]);
    }
  });

  it("uses the cookie session only, with CSRF and a key on every write", () => {
    for (const [method, id, operation] of operations()) {
      if (method === "get") {
        expect(operation.security, id).toEqual([{ sessionCookie: [] }]);
        expect(operation.requestBody, id).toBeUndefined();
        continue;
      }
      expect(operation.security, id).toEqual([
        { sessionCookie: [], csrfToken: [] },
      ]);
      expect(refs(operation), id).toContain(
        "#/components/parameters/IdempotencyKey",
      );
      expect(refs(operation).includes("#/components/parameters/IfMatch"), id)
        .toBe(method !== "post");
    }
  });

  it("documents a closed status set and error list per operation", () => {
    for (const [, id, operation] of operations()) {
      expect(Object.keys(operation.responses).sort(), id).toEqual(
        [...STATUSES[id]].sort(),
      );
    }
    const create = doc.paths["/tracks"].post;
    expect(errorCodes(create, "404")).toContain("project_not_found");
    expect(errorCodes(create, "409")).toContain("track_limit");
    expect(errorCodes(create, "422")).toContain("document_invalid");
    const put = doc.paths["/tracks/{id}"].put;
    expect(errorCodes(put, "404")).toContain("track_entry_not_found");
    expect(errorCodes(put, "412")).toContain("revision_mismatch");
  });

  it("closes every schema and pins the field limits", () => {
    for (const name of [
      "TrackLink",
      "TrackEntryContent",
      "TrackEntry",
      "TrackEntryResponse",
      "TrackEntryListResponse",
      "TrackEntryDeleteResponse",
      "TrackRevisionError",
    ]) {
      expect(schemas[name].additionalProperties, name).toBe(false);
    }
    expect(schemas.TrackKind.enum).toEqual([
      "learning",
      "work",
      "project",
      "achievement",
      "note",
    ]);
    const content = schemas.TrackEntryContent;
    expect(content.required).toEqual(["date", "kind", "title"]);
    expect(content.properties.technologies.maxItems).toBe(10);
    expect(content.properties.links.maxItems).toBe(5);
  });
});
