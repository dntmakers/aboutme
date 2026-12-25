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

const operations = () =>
  Object.entries(SURFACE).flatMap(([path, methods]) =>
    Object.entries(methods).map(
      ([method, id]) => [method, id, doc.paths[path][method]] as const,
    ),
  );

const resolve = (ref: string) =>
  ref
    .split("/")
    .slice(1)
    .reduce((node: any, key) => node[key], doc);

const codes = (name: string) =>
  [
    ...String(doc.components.responses[name].description).matchAll(
      /`([a-z_]+)`/g,
    ),
  ].map((match) => match[1]);

describe("private tracks surface", () => {
  it("declares exactly the five session-only operations", () => {
    expect(
      Object.keys(doc.paths).filter((path) => path.startsWith("/tracks")),
    ).toEqual(Object.keys(SURFACE));
    for (const [method, id, operation] of operations()) {
      expect(operation.operationId).toBe(id);
      expect(operation.security).toEqual(
        method === "get"
          ? [{ sessionCookie: [] }]
          : [{ sessionCookie: [], csrfToken: [] }],
      );
      expect(Object.keys(operation.responses).sort()).toEqual(STATUSES[id]);
    }
  });

  it("requires the write headers", () => {
    const refs = (method: string, path: string) =>
      (doc.paths[path][method].parameters ?? []).map((p: any) => p.$ref);
    expect(refs("post", "/tracks")).toEqual([
      "#/components/parameters/IdempotencyKey",
    ]);
    for (const method of ["put", "delete"]) {
      expect(refs(method, "/tracks/{id}")).toEqual([
        "#/components/parameters/IfMatch",
        "#/components/parameters/IdempotencyKey",
      ]);
    }
  });

  it("closes the schemas and bounds every field", () => {
    for (const name of ["TrackLink", "TrackEntryContent", "TrackEntry"]) {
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

  it("names the closed error codes", () => {
    expect(codes("TrackEntryNotFound")).toEqual(["track_entry_not_found"]);
    expect(codes("TrackProjectNotFound")).toContain("project_not_found");
    expect(codes("TrackConflict")).toEqual([
      "track_limit",
      "idempotency_key_reuse",
    ]);
    expect(codes("TrackRevisionMismatch")).toEqual(["revision_mismatch"]);
    expect(codes("TrackDocumentInvalid")).toEqual(["document_invalid"]);
    const stale = resolve("#/components/schemas/TrackRevisionError");
    expect(JSON.stringify(stale)).toContain("#/components/schemas/TrackEntry");
  });
});
