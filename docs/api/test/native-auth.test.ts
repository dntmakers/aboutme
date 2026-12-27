import { readFileSync } from "node:fs";
import { parse } from "yaml";
import { describe, expect, it } from "vitest";

const doc = parse(readFileSync("docs/api/openapi.yaml", "utf8")) as any;
const METHODS = ["get", "head", "post", "put", "patch", "delete"];

const NATIVE_OPERATIONS = [
  "getMe",
  "deleteAccount",
  "postAuthLogout",
  "getSessions",
  "deleteSessions",
  "deleteSession",
  "listAgentGrants",
  "revokeAgentGrant",
  "listResumes",
  "createResume",
  "getResume",
  "updateResumeMetadata",
  "deleteResume",
  "publishResume",
  "upsertResumeEntry",
  "deleteResumeEntry",
  "updateResumeSection",
  "updateResumeStructure",
  "updateResumePersonalDetails",
  "downloadResumePDF",
  "headResumePDF",
  "uploadResumePhoto",
  "getResumePhoto",
  "updateResumePhotoCrop",
  "deleteResumePhoto",
  "linkResumeProject",
  "refreshResumeProjectEntry",
  "listResumeCheckpoints",
  "getResumeCheckpoint",
  "restoreResumeCheckpoint",
  "deleteResumeCheckpoint",
  "clearResumeCheckpoints",
  "listProjects",
  "createProject",
  "getProject",
  "replaceProject",
  "deleteProject",
  "listTrackEntries",
  "createTrackEntry",
  "getTrackEntry",
  "replaceTrackEntry",
  "deleteTrackEntry",
  "listResumeProposals",
  "acceptResumeProposal",
  "rejectResumeProposal",
  "listProjectProposals",
  "acceptProjectProposal",
  "rejectProjectProposal",
  "getOwnerEvents",
  "listResumeViewCounts",
  "getResumeViewCounts",
  "reauthNativeSession",
];

const COOKIE_ONLY = [
  "putMePassword",
  "getAccountExport",
  "getOAuthConsent",
  "postOAuthConsentDecision",
  "getNativeAuthorization",
  "decideNativeAuthorization",
  "updateResumeCustomization",
];

function operations(): [string, string, any][] {
  return Object.entries<any>(doc.paths).flatMap(([path, item]) =>
    METHODS.filter((method) => item[method]).map(
      (method) => [path, method, item[method]] as [string, string, any],
    ),
  );
}

function usesNative(operation: any): boolean {
  return (operation.security ?? []).some((entry: any) => entry.nativeBearer);
}

function body(operation: any): any {
  const name = operation.requestBody.content[
    "application/json"
  ].schema.$ref.replace("#/components/schemas/", "");
  return doc.components.schemas[name];
}

describe("native app authentication contract", () => {
  it("accepts the app bearer on exactly the closed operation list", () => {
    const listed = operations()
      .filter(([, , operation]) => usesNative(operation))
      .map(([, , operation]) => operation.operationId);
    expect(listed.sort()).toEqual([...NATIVE_OPERATIONS].sort());
  });

  it("never joins the bearer to a cookie or CSRF token", () => {
    for (const [path, method, operation] of operations()) {
      for (const entry of operation.security ?? []) {
        if (entry.nativeBearer) {
          expect(Object.keys(entry), `${method} ${path}`).toEqual([
            "nativeBearer",
          ]);
        }
      }
    }
  });

  it("keeps sign-in changes, export, consent, evidence and customization cookie-only", () => {
    const byId = new Map(
      operations().map(([, , operation]) => [operation.operationId, operation]),
    );
    for (const id of COOKIE_ONLY) {
      expect(byId.get(id), id).toBeDefined();
      expect(usesNative(byId.get(id)), id).toBe(false);
    }
    for (const [path, method, operation] of operations()) {
      if (
        /^\/(me\/(password|identities|second-factor|export)|github-evidence|auth\/(password|second-factor|google|github|linkedin))/.test(
          path,
        ) ||
        /^\/projects\/\{id\}\/evidence/.test(path)
      ) {
        expect(usesNative(operation), `${method} ${path}`).toBe(false);
      }
    }
  });

  it("defines the bearer scheme", () => {
    expect(doc.components.securitySchemes.nativeBearer).toMatchObject({
      type: "http",
      scheme: "bearer",
    });
  });

  it("defines the five sign-in operations and their authentication", () => {
    const cookie = [{ sessionCookie: [] }];
    const cookieWrite = [{ sessionCookie: [], csrfToken: [] }];
    const expected: [string, string, string, unknown, string][] = [
      [
        "get",
        "/auth/native/authorization",
        "getNativeAuthorization",
        cookie,
        "200",
      ],
      [
        "post",
        "/auth/native/authorization",
        "decideNativeAuthorization",
        cookieWrite,
        "200",
      ],
      ["post", "/auth/native/token", "exchangeNativeCode", [], "200"],
      ["post", "/auth/native/refresh", "refreshNativeSession", [], "200"],
      [
        "post",
        "/auth/native/reauth",
        "reauthNativeSession",
        [{ nativeBearer: [] }],
        "204",
      ],
    ];
    for (const [method, path, id, security, success] of expected) {
      const operation = doc.paths[path][method];
      expect(operation.operationId).toBe(id);
      expect(operation.security, id).toEqual(security);
      expect(
        Object.keys(operation.responses).filter((status) =>
          /^[23]/.test(status),
        ),
        id,
      ).toEqual([success]);
      for (const status of ["404", "503"]) {
        expect(operation.responses[status], `${id} ${status}`).toBeDefined();
      }
      if (method === "post") {
        for (const status of ["413", "415", "429"]) {
          expect(operation.responses[status], `${id} ${status}`).toBeDefined();
        }
      }
    }
    expect(
      Object.keys(doc.paths).filter((path) => path.startsWith("/auth/native")),
    ).toHaveLength(4);
  });

  it("closes the query and every body", () => {
    const query = doc.paths["/auth/native/authorization"].get.parameters;
    expect(query.map((parameter: any) => parameter.name).sort()).toEqual([
      "client_id",
      "code_challenge",
      "code_challenge_method",
      "platform",
      "purpose",
      "redirect_uri",
      "response_type",
      "state",
    ]);
    expect(query.every((parameter: any) => parameter.required)).toBe(true);
    const fields: Record<string, string[]> = {
      "/auth/native/authorization": [
        "clientId",
        "codeChallenge",
        "codeChallengeMethod",
        "decision",
        "platform",
        "purpose",
        "redirectUri",
        "responseType",
        "state",
      ],
      "/auth/native/token": ["clientId", "code", "codeVerifier", "redirectUri"],
      "/auth/native/reauth": [
        "clientId",
        "code",
        "codeVerifier",
        "redirectUri",
      ],
      "/auth/native/refresh": ["clientId", "refreshToken"],
    };
    for (const [path, names] of Object.entries(fields)) {
      const schema = body(doc.paths[path].post);
      expect(schema.additionalProperties, path).toBe(false);
      expect(Object.keys(schema.properties).sort(), path).toEqual(names);
      expect([...schema.required].sort(), path).toEqual(names);
    }
  });

  it("returns a closed token set with distinct prefixes", () => {
    const tokens = doc.components.schemas.NativeTokens;
    expect(tokens.additionalProperties).toBe(false);
    expect([...tokens.required].sort()).toEqual([
      "accessExpiresAt",
      "accessToken",
      "refreshToken",
      "sessionExpiresAt",
      "sessionId",
      "userId",
    ]);
    expect(Object.keys(tokens.properties).sort()).toEqual(
      [...tokens.required].sort(),
    );
    expect(tokens.properties.accessToken.pattern).toMatch(/^\^amna_/);
    expect(tokens.properties.refreshToken.pattern).toMatch(/^\^amnr_/);
  });

  it("names the client of every listed session", () => {
    const device = doc.components.schemas.SessionDevice;
    expect(device.required).toContain("client");
    expect(device.properties.client.enum).toEqual(["browser", "native"]);
  });
});
