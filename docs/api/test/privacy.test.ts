import { readFileSync } from "node:fs";
import { parse } from "yaml";
import { describe, expect, it } from "vitest";

const doc = parse(readFileSync("docs/api/openapi.yaml", "utf8"));

describe("account privacy contract", () => {
  it("keeps account export cookie-only and deletion CSRF-protected for a cookie", () => {
    const exported = doc.paths["/me/export"]?.get;
    const deleted = doc.paths["/me"]?.delete;
    expect(exported?.operationId).toBe("getAccountExport");
    expect(deleted?.operationId).toBe("deleteAccount");
    expect(exported?.security).toEqual([{ sessionCookie: [] }]);
    expect(deleted?.security).toEqual([
      { sessionCookie: [], csrfToken: [] },
      { nativeBearer: [] },
    ]);
    for (const operation of [exported, deleted]) {
      expect(operation.requestBody).toBeUndefined();
      expect(operation.parameters ?? []).toEqual([]);
      expect(operation.responses["405"]).toBeDefined();
      expect(operation.responses["429"]).toBeDefined();
      expect(operation.responses["503"]).toBeDefined();
    }
    expect(deleted.responses["204"].content).toBeUndefined();
    expect(deleted.responses["204"].headers["Clear-Site-Data"]).toBeDefined();
  });

  it("closes the portable envelope and excludes credential fields", () => {
    const schemas = doc.components.schemas;
    expect(schemas.AccountExport?.additionalProperties).toBe(false);
    const bundle = schemas.AccountExport?.properties.data;
    expect(bundle?.additionalProperties).toBe(false);
    expect(bundle?.required).toEqual([
      "exportVersion",
      "exportedAt",
      "account",
      "resumes",
      "projects",
      "tracks",
      "writtenReviews",
      "removedReviews",
      "reviewBlocks",
    ]);
    expect(bundle?.properties.exportVersion.const).toBe(7);
    expect(bundle?.properties.tracks.maxItems).toBe(1000);
    expect(bundle?.properties.tracks.items.$ref).toBe(
      "#/components/schemas/TrackEntry",
    );
    expect(bundle?.properties.resumes.maxItems).toBe(3);
    const exportedResume = schemas.AccountExportResume?.allOf[1];
    expect(exportedResume.required).toContain("checkpoints");
    expect(exportedResume.properties.checkpoints).toEqual({
      type: "array",
      maxItems: 50,
      items: { $ref: "#/components/schemas/ResumeCheckpoint" },
    });
    expect(exportedResume.required).toContain("proposals");
    expect(exportedResume.properties.proposals.items).toEqual({
      $ref: "#/components/schemas/AccountExportProposal",
    });
    expect(doc.paths["/me/export"].get.description).toContain(
      "40,894,464 bytes",
    );
    const exported = schemas.AccountExportProposal?.properties.changes.items;
    for (const held of [exported, schemas.AccountExportProjectProposal]) {
      expect(held.required).toContain("claims");
      expect(held.properties.claims.items.$ref).toBe(
        "#/components/schemas/AccountExportProposalClaim",
      );
    }
    for (const name of ["ResumeProposalChange", "ProjectProposal"] as const) {
      expect(schemas[name]?.required).toContain("claims");
    }
    expect(schemas.ProposalClaim?.required).toEqual([
      "field",
      "line",
      "reasons",
      "numbers",
      "source",
    ]);
    expect(schemas.ProposalSource?.properties.note.maxLength).toBe(80);
    expect(exportedResume.required).toEqual(
      expect.arrayContaining(["reviews", "removedReviews"]),
    );
    for (const [reviews, name, maxItems] of [
      [exportedResume.properties.reviews, "ReceivedReview", 50],
      [exportedResume.properties.removedReviews, "RemovedReview", 200],
      [bundle?.properties.writtenReviews, "WrittenReview", 50],
      [bundle?.properties.removedReviews, "RemovedReview", 50],
      [bundle?.properties.reviewBlocks, "ReviewBlock", 200],
    ] as const) {
      expect(reviews.maxItems, name).toBe(maxItems);
      expect(reviews.items.$ref).toBe(`#/components/schemas/${name}`);
    }
    expect(bundle?.properties.projects.maxItems).toBe(30);
    expect(bundle?.properties.projects.items.$ref).toBe(
      "#/components/schemas/AccountExportProject",
    );
    const exportProject = schemas.AccountExportProject;
    expect(exportProject?.allOf[0].$ref).toBe(
      "#/components/schemas/ProjectRecord",
    );
    expect(exportProject?.allOf[1].required).toEqual(["evidence", "proposals"]);
    expect(exportProject?.unevaluatedProperties).toBe(false);
    expect(schemas.AccountExportProfile?.required).toEqual([
      "id",
      "email",
      "name",
      "createdAt",
      "updatedAt",
      "linkedProviders",
    ]);
    expect(Object.keys(schemas.AccountExportProfile?.properties ?? {})).toEqual(
      schemas.AccountExportProfile?.required,
    );
    expect(schemas.AccountExportPhoto?.anyOf[1].properties.data.maxLength).toBe(
      2796204,
    );
    expect(
      schemas.AccountExportPhoto?.anyOf[1].properties.mediaType.enum,
    ).toEqual(["image/jpeg", "image/png"]);
    expect(
      schemas.AccountExportDocument?.allOf[1].properties.personalDetails
        .properties.photo,
    ).toBe(false);
  });

  it("declares a fixed private attachment and current schema header", () => {
    const response = doc.paths["/me/export"]?.get.responses["200"];
    expect(response?.headers["Content-Disposition"].schema.const).toBe(
      'attachment; filename="aboutme-export.json"',
    );
    expect(response?.headers["Cache-Control"].schema.const).toBe(
      "no-store, no-transform",
    );
    expect(response?.headers["X-Resume-Schema-Version"]).toBeDefined();
    expect(response?.content["application/json"].schema.$ref).toBe(
      "#/components/schemas/AccountExport",
    );
  });
});
