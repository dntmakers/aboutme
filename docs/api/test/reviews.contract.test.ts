import { readFileSync } from "node:fs";
import { describe, expect, it } from "vitest";
import { parse } from "yaml";

const doc = parse(readFileSync("docs/api/openapi.yaml", "utf8")) as any;

const SURFACE: Record<string, Record<string, string>> = {
  "/review-targets/{slug}": {
    get: "getReviewTarget",
    put: "saveReview",
  },
  "/reviews": { get: "listWrittenReviews" },
  "/reviews/{reviewId}": {
    get: "getWrittenReview",
    delete: "deleteWrittenReview",
  },
  "/review-counts": { get: "listReviewCounts" },
  "/resumes/{id}/reviews": { get: "listReceivedReviews" },
  "/resumes/{id}/reviews/seen": { post: "markReviewsSeen" },
  "/resumes/{id}/reviews/{reviewId}": { delete: "deleteReceivedReview" },
  "/resumes/{id}/reviews/{reviewId}/comments/{commentId}": {
    patch: "setReviewCommentResolved",
  },
  "/resumes/{id}/reviews/{reviewId}/block": { post: "blockReviewer" },
  "/review-blocks": { get: "listReviewBlocks" },
  "/review-blocks/{blockId}": { delete: "deleteReviewBlock" },
};

const operations = (): [string, string, any][] =>
  Object.entries(SURFACE).flatMap(([path, methods]) =>
    Object.keys(methods).map(
      (method) =>
        [path, method, doc.paths?.[path]?.[method]] as [string, string, any],
    ),
  );

const refs = (operation: any): string[] =>
  (operation.parameters ?? []).map((p: any) => p.$ref ?? `${p.in}:${p.name}`);

describe("shared review surface", () => {
  it("declares exactly these routes and operation ids", () => {
    const declared = Object.keys(doc.paths).filter((p) => p.includes("review"));
    expect(declared.sort()).toEqual(Object.keys(SURFACE).sort());
    for (const [path, methods] of Object.entries(SURFACE)) {
      for (const [method, id] of Object.entries(methods)) {
        expect(doc.paths[path][method]?.operationId, `${method} ${path}`).toBe(
          id,
        );
      }
    }
  });

  it("requires a session, and a CSRF token on every mutation", () => {
    for (const [path, method, operation] of operations()) {
      expect(operation.security, `${method} ${path}`).toEqual(
        method === "get"
          ? [{ sessionCookie: [] }]
          : [{ sessionCookie: [], csrfToken: [] }],
      );
      expect(refs(operation), `${method} ${path}`).not.toContain(
        "#/components/parameters/IdempotencyKey",
      );
    }
  });

  it("sends no body with a delete or a block", () => {
    for (const [path, method, operation] of operations()) {
      if (method === "delete" || path.endsWith("/block")) {
        expect(operation.requestBody, `${method} ${path}`).toBeUndefined();
      }
    }
  });

  it("guards save and resolve with the review revision", () => {
    const resolve =
      doc.paths["/resumes/{id}/reviews/{reviewId}/comments/{commentId}"].patch;
    expect(refs(resolve)).toContain("#/components/parameters/ReviewIfMatch");
    expect(resolve.responses["412"]).toBeTruthy();
    const save = doc.paths["/review-targets/{slug}"].put;
    expect(save.responses["412"]).toBeTruthy();
    expect(save.responses["428"]).toBeTruthy();
  });
});
