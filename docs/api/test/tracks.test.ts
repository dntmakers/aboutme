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

const resolve = (ref: string) =>
  ref
    .split("/")
    .slice(1)
    .reduce((node: any, key) => node[key], doc);

const codes = (response: any) =>
  [...String(response.description).matchAll(/`([a-z_]+)`/g)].map(
    (match) => match[1],
  );

const namedCodes = (name: string) => codes(doc.components.responses[name]);

const errorCodes = (operation: any, status: string) =>
  codes(resolve(operation.responses[status].$ref));

describe("private tracks surface", () => {
  it("declares exactly the five owner operations", () => {
    expect(
      Object.keys(doc.paths).filter((path) => path.startsWith("/tracks")),
    ).toEqual(Object.keys(SURFACE));
    for (const [path, methods] of Object.entries(SURFACE)) {
      const methodsDeclared = Object.keys(doc.paths[path]).filter((key) =>
        HTTP_METHODS.includes(key),
      );
      expect(methodsDeclared.sort(), path).toEqual(Object.keys(methods).sort());
    }
    for (const [, id, operation] of operations()) {
      expect(operation.operationId).toBe(id);
      expect(operation.tags, id).toEqual(["tracks"]);
    }
  });

  it("accepts the owner session, with CSRF on every cookie write", () => {
    for (const [method, id, operation] of operations()) {
      if (method === "get") {
        expect(operation.security, id).toEqual([
          { sessionCookie: [] },
          { nativeBearer: [] },
        ]);
        expect(operation.requestBody, id).toBeUndefined();
        continue;
      }
      expect(operation.security, id).toEqual([
        { sessionCookie: [], csrfToken: [] },
        { nativeBearer: [] },
      ]);
    }
  });

  it("requires the write headers", () => {
    expect(refs(doc.paths["/tracks"].post)).toEqual([
      "#/components/parameters/IdempotencyKey",
    ]);
    for (const method of ["put", "delete"]) {
      expect(refs(doc.paths["/tracks/{id}"][method])).toEqual([
        "#/components/parameters/IfMatch",
        "#/components/parameters/IdempotencyKey",
      ]);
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

  it("names the closed error codes", () => {
    expect(namedCodes("TrackEntryNotFound")).toEqual(["track_entry_not_found"]);
    expect(namedCodes("TrackProjectNotFound")).toContain("project_not_found");
    expect(namedCodes("TrackConflict")).toEqual([
      "track_limit",
      "idempotency_key_reuse",
    ]);
    expect(namedCodes("TrackRevisionMismatch")).toEqual(["revision_mismatch"]);
    expect(namedCodes("TrackDocumentInvalid")).toEqual(["document_invalid"]);
    const stale = resolve("#/components/schemas/TrackRevisionError");
    expect(JSON.stringify(stale)).toContain("#/components/schemas/TrackEntry");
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
    const content = schemas.TrackEntryContent;
    expect(content.required).toEqual(["date", "kind", "title"]);
    expect(content.properties.title.maxLength).toBe(120);
    expect(content.properties.body.maxLength).toBe(8192);
    expect(content.properties.technologies.maxItems).toBe(10);
    expect(content.properties.technologies.items.maxLength).toBe(40);
    expect(content.properties.links.maxItems).toBe(5);
    expect(schemas.TrackLink.properties.url.maxLength).toBe(1024);
    expect(schemas.TrackLink.properties.label.maxLength).toBe(80);
    expect(schemas.TrackKind.enum).toEqual([
      "learning",
      "work",
      "project",
      "achievement",
      "note",
    ]);
    expect(schemas.TrackWriter.enum).toEqual(["owner", "agent"]);
    const list = schemas.TrackEntryListResponse.properties.data;
    expect(list.properties.total.maximum).toBe(1000);
    expect(list.properties.technologies.maxItems).toBe(200);
  });
});
