import { readFileSync } from "node:fs";
import { parse } from "yaml";
import { describe, expect, it } from "vitest";

const doc = parse(readFileSync("docs/api/openapi.yaml", "utf8")) as any;
const schemas = doc.components.schemas;
const day = 24 * 60 * 60 * 1000;

describe("received reviews", () => {
  const list = doc.paths["/resumes/{id}/reviews"].get;
  const content = list.responses["200"].content["application/json"];
  const data = content.schema.allOf[1].properties.data;

  it("returns standing and removed reviews in one closed object", () => {
    expect(list.operationId).toBe("listReceivedReviews");
    expect(list.security).toEqual([{ sessionCookie: [] }]);
    expect(data.type).toBe("object");
    expect(data.additionalProperties).toBe(false);
    expect(data.required).toEqual(["reviews", "removed"]);
    expect(Object.keys(data.properties)).toEqual(data.required);
    expect(data.properties.reviews).toMatchObject({
      type: "array",
      maxItems: 50,
      items: { $ref: "#/components/schemas/ReceivedReview" },
    });
    expect(data.properties.removed).toMatchObject({
      type: "array",
      maxItems: 200,
      items: { $ref: "#/components/schemas/RemovedReview" },
    });
  });

  it("shows expiry times that match the stated ages", () => {
    const [review] = content.example.data.reviews;
    const [removed] = content.example.data.removed;
    expect(Date.parse(review.expiresAt) - Date.parse(review.updatedAt)).toBe(
      178 * day,
    );
    expect(Date.parse(removed.expiresAt) - Date.parse(removed.removedAt)).toBe(
      7 * day,
    );
    for (const name of ["WrittenReviewSummary", "ReceivedReview"]) {
      expect(schemas[name].properties.expiresAt.description).toContain(
        "178 days after `updatedAt`",
      );
    }
    expect(schemas.RemovedReview.properties.expiresAt.description).toContain(
      "7 days after `removedAt`",
    );
  });
});

describe("removed reviews", () => {
  it("carry no text, account or resume identity", () => {
    const removed = schemas.RemovedReview;
    expect(removed.additionalProperties).toBe(false);
    expect(removed.required).toEqual([
      "id",
      "reviewerName",
      "removedBy",
      "createdAt",
      "removedAt",
      "expiresAt",
    ]);
    expect(Object.keys(removed.properties)).toEqual(removed.required);
    expect(removed.properties.removedBy.enum).toEqual(["writer", "owner"]);
  });

  it("are stated by both deletes and accepted by the block", () => {
    const received = doc.paths["/resumes/{id}/reviews/{reviewId}"].delete;
    const written = doc.paths["/reviews/{reviewId}"].delete;
    for (const operation of [received, written]) {
      expect(operation.description).toContain("record without text for 7 days");
    }
    const block =
      doc.paths["/resumes/{id}/reviews/{reviewId}/block"].post.description;
    expect(block).toContain("for 7 days, from a deleted one");
    expect(block).toContain("answers `204`");
  });
});

describe("review text", () => {
  it("names the invisible characters a save accepts", () => {
    expect(schemas.SaveReviewRequest.description).toContain(
      "invisible characters other than U+200D, U+FE0E and U+FE0F",
    );
  });
});
