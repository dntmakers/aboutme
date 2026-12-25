import { readFileSync } from "node:fs";
import { parse } from "yaml";
import { describe, expect, it } from "vitest";

const doc = parse(readFileSync("docs/api/openapi.yaml", "utf8")) as any;

describe("GET /capabilities", () => {
  const op = doc.paths["/capabilities"]?.get;

  it("exists, is unauthenticated, and is the only method on its path", () => {
    expect(op?.operationId).toBe("getCapabilities");
    expect(op.security).toEqual([]);
    expect(Object.keys(doc.paths["/capabilities"])).toEqual(["get"]);
  });

  it("returns the required feature booleans and the enabled providers in the data envelope", () => {
    const schema = doc.components.schemas.Capabilities;
    expect(schema.type).toBe("object");
    expect(schema.additionalProperties).toBe(false);
    expect(schema.required.sort()).toEqual([
      "agentAccess",
      "changeReview",
      "githubEvidence",
      "nativeApp",
      "passkeyEnrollment",
      "passwordRegistration",
      "providerLogin",
      "providers",
      "signInToView",
      "totpEnrollment",
      "tracks",
    ]);
    expect(schema.properties.tracks.type).toBe("boolean");
    expect(schema.properties.passwordRegistration.type).toBe("boolean");
    expect(schema.properties.providerLogin.type).toBe("boolean");
    expect(schema.properties.agentAccess.type).toBe("boolean");
    expect(schema.properties.passkeyEnrollment.type).toBe("boolean");
    expect(schema.properties.totpEnrollment.type).toBe("boolean");
    expect(schema.properties.signInToView.type).toBe("boolean");
    expect(schema.properties.changeReview.type).toBe("boolean");
    expect(schema.properties.providers.type).toBe("array");
    expect(schema.properties.providers.uniqueItems).toBe(true);
    expect(schema.properties.providers.items.enum).toEqual([
      "google",
      "github",
      "linkedin",
    ]);
    const ok = op.responses["200"].content["application/json"].schema;
    const data = ok.allOf.find((part: any) => part.properties?.data);
    expect(data.properties.data.$ref).toBe("#/components/schemas/Capabilities");
  });

  it("returns null or the smallest supported app builds for nativeApp", () => {
    const { Capabilities, NativeAppCapability } = doc.components.schemas;
    expect(Capabilities.properties.nativeApp.oneOf).toEqual([
      { $ref: "#/components/schemas/NativeAppCapability" },
      { type: "null" },
    ]);
    expect(NativeAppCapability.additionalProperties).toBe(false);
    expect(NativeAppCapability.required).toEqual(["minimumBuild"]);
    const builds = NativeAppCapability.properties.minimumBuild;
    expect(builds.additionalProperties).toBe(false);
    expect(builds.required).toEqual(["ios", "android"]);
    expect(builds.properties.ios).toMatchObject({ type: "integer", minimum: 1 });
    expect(builds.properties.android).toMatchObject({
      type: "integer",
      minimum: 1,
    });
  });

  it("documents no-store caching", () => {
    expect(op.description).toMatch(/no-store/);
  });
});

describe("provider operations are conditional", () => {
  for (const provider of ["google", "github", "linkedin"]) {
    for (const path of [
      `/auth/${provider}/start`,
      `/auth/${provider}/callback`,
    ]) {
      it(`${path} says it is registered only when PROVIDER_LOGIN_ENABLED enables ${provider}`, () => {
        for (const method of Object.keys(doc.paths[path])) {
          expect(doc.paths[path][method].description).toContain(
            `\`PROVIDER_LOGIN_ENABLED\` enables \`${provider}\``,
          );
        }
      });
    }
  }
});
