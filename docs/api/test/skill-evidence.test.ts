import { readFileSync } from "node:fs";
import { parse } from "yaml";
import { describe, expect, it } from "vitest";

const doc = parse(readFileSync("docs/api/openapi.yaml", "utf8")) as any;
const schemas = doc.components.schemas;
const operation = doc.paths["/skill-evidence"].get;

const NAMES = [
  "SkillEvidence",
  "SkillEvidenceResponse",
  "SkillEvidenceResume",
  "SkillEvidenceProject",
  "SkillEvidenceSkill",
  "SkillEvidenceListing",
  "SkillEvidenceMatch",
];

describe("skill evidence surface", () => {
  it("declares one read with the session cookie only", () => {
    expect(
      Object.keys(doc.paths).filter((path) => path.includes("skill")),
    ).toEqual(["/skill-evidence"]);
    expect(Object.keys(doc.paths["/skill-evidence"])).toEqual(["get"]);
    expect(operation.operationId).toBe("getSkillEvidence");
    expect(operation.security).toEqual([{ sessionCookie: [] }]);
    expect(operation.requestBody).toBeUndefined();
  });

  it("takes one optional resume id and nothing else", () => {
    expect(operation.parameters).toEqual([
      { $ref: "#/components/parameters/SkillEvidenceResumeID" },
    ]);
    expect(doc.components.parameters.SkillEvidenceResumeID).toMatchObject({
      name: "resumeId",
      in: "query",
      required: false,
      schema: { type: "string", format: "uuid" },
    });
  });

  it("documents a closed status set", () => {
    expect(Object.keys(operation.responses).sort()).toEqual([
      "200",
      "400",
      "401",
      "404",
      "405",
      "429",
      "500",
    ]);
    expect(
      doc.components.responses.SkillEvidenceMethodNotAllowed.headers.Allow
        .schema.const,
    ).toBe("GET, HEAD");
  });

  it("closes every response schema and requires each property", () => {
    for (const name of NAMES) {
      const schema = schemas[name];
      expect(schema.additionalProperties, name).toBe(false);
      expect([...schema.required].sort(), name).toEqual(
        Object.keys(schema.properties).sort(),
      );
    }
  });

  it("holds the three states and no score", () => {
    expect(schemas.SkillEvidenceState.enum).toEqual([
      "github",
      "project",
      "none",
    ]);
    const properties = NAMES.flatMap((name) =>
      Object.keys(schemas[name].properties),
    );
    for (const banned of ["level", "score", "rank", "percentage", "total"]) {
      expect(properties).not.toContain(banned);
    }
  });

  it("bounds every list", () => {
    const evidence = schemas.SkillEvidence.properties;
    expect(evidence.resumes.maxItems).toBe(3);
    expect(evidence.projects.maxItems).toBe(30);
    expect(evidence.skills.maxItems).toBe(100);
    expect(schemas.SkillEvidenceSkill.properties.listings.maxItems).toBe(3);
    expect(schemas.SkillEvidenceSkill.properties.matches.maxItems).toBe(30);
  });
});
