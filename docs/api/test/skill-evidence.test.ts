import { readFileSync } from "node:fs";
import { parse } from "yaml";
import { describe, expect, it } from "vitest";

const doc = parse(readFileSync("docs/api/openapi.yaml", "utf8")) as any;
const schemas = doc.components.schemas;
const operation = doc.paths["/skill-evidence"].get;

const SCHEMAS = [
  "SkillEvidenceResume",
  "SkillEvidenceProject",
  "SkillEvidenceListing",
  "SkillEvidenceMatch",
  "SkillEvidenceSkill",
  "SkillEvidence",
];

describe("skill evidence surface", () => {
  it("declares one read with a session cookie and no other security", () => {
    expect(Object.keys(doc.paths["/skill-evidence"])).toEqual(["get"]);
    expect(operation.operationId).toBe("getSkillEvidence");
    expect(operation.security).toEqual([{ sessionCookie: [] }]);
    expect(operation.parameters).toEqual([
      { $ref: "#/components/parameters/SkillEvidenceResumeID" },
    ]);
    expect(Object.keys(operation.responses)).toEqual([
      "200",
      "400",
      "401",
      "404",
      "405",
      "429",
      "500",
    ]);
  });

  it("closes every object and requires every property", () => {
    for (const name of SCHEMAS) {
      const schema = schemas[name];
      expect(schema.additionalProperties, name).toBe(false);
      expect(Object.keys(schema.properties).sort(), name).toEqual(
        [...schema.required].sort(),
      );
    }
  });

  it("states the bounds and the closed states", () => {
    const view = schemas.SkillEvidence.properties;
    expect(view.skills.maxItems).toBe(100);
    expect(view.projects.maxItems).toBe(30);
    expect(view.resumes.maxItems).toBe(3);
    expect(schemas.SkillEvidenceState.enum).toEqual([
      "github",
      "project",
      "none",
    ]);
  });

  it("carries no score, level or ranking field", () => {
    const names = SCHEMAS.flatMap((name) =>
      Object.keys(schemas[name].properties),
    );
    expect(names.join(" ")).not.toMatch(/score|level|percent|rank|total/i);
  });
});
