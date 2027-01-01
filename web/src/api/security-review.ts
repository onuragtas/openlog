// Reviews of findings with AI (docs/contracts/security-review.md, D-173): the settings, the reviews of a finding and the notes they are given.
import { keepPreviousData, queryOptions } from "@tanstack/react-query";
import { api, expectOk, unwrap } from "./client";
import type { components } from "./schema.gen";

type S = components["schemas"];

export type SecurityReview = S["SecurityReview"];
export type SecurityReviewList = S["SecurityReviewList"];
export type SecurityReviewStep = S["SecurityReviewStep"];
export type SecurityReviewSettings = S["SecurityReviewSettings"];
export type SecurityReviewSettingsInput = S["SecurityReviewSettingsInput"];
export type SecurityOwnReviewer = S["SecurityOwnReviewer"];
export type SecurityReviewer = S["SecurityReviewer"];
export type SecurityReviewTest = S["SecurityReviewTest"];
export type SecurityReviewNote = S["SecurityReviewNote"];
export type SecurityReviewNoteInput = S["SecurityReviewNoteInput"];
export type SecurityQuestion = S["SecurityQuestion"];
export type SecurityReviewNoteScope = S["SecurityReviewNoteScope"];

/** A review takes a minute or two; each question it asks is shown. */
export const REVIEW_POLL_MS = 3_000;

export const reviewIsRunning = (r: Pick<SecurityReview, "status"> | undefined) => r?.status === "queued" || r?.status === "running";

export const securityReviewsKey = (findingId: string) => ["security-reviews", findingId] as const;

export const securityReviewsQuery = (findingId: string) =>
  queryOptions({
    queryKey: securityReviewsKey(findingId),
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/findings/{id}/reviews", { params: { path: { id: findingId } }, signal })),
    retry: false,
    refetchInterval: (q) => (reviewIsRunning(q.state.data?.reviews[0]) ? REVIEW_POLL_MS : false),
  });

export async function requestSecurityReview(findingId: string): Promise<SecurityReviewList> {
  return unwrap(await api.POST("/api/v1/security/findings/{id}/reviews", { params: { path: { id: findingId } } }));
}

/** What was sent for a review. Every read is an audit event, so it is read once, when somebody asks for it. */
export const securityReviewQuery = (findingId: string, id: string) =>
  queryOptions({
    queryKey: ["security-review", findingId, id],
    queryFn: async () => unwrap(await api.GET("/api/v1/security/findings/{id}/reviews/{review_id}", { params: { path: { id: findingId, review_id: id } } })),
    staleTime: Infinity,
    gcTime: 0,
    refetchInterval: false,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
    meta: { autoRefresh: false },
  });

export const securityReviewSettingsQuery = () =>
  queryOptions({
    queryKey: ["security", "review-settings"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/review-settings", { signal })),
    retry: false,
    // Somebody is at the server and waits for the page to see it: a sign-in, an installation, a test.
    refetchInterval: (q) => {
      const s = q.state.data;
      return s?.provider === "own" && (s.own?.problem || s.own?.reviewers.some((r) => r.test && !r.test.finished_at)) ? REVIEW_POLL_MS : false;
    },
  });

export async function updateSecurityReviewSettings(input: SecurityReviewSettingsInput): Promise<SecurityReviewSettings> {
  return unwrap(await api.PUT("/api/v1/security/review-settings", { body: input }));
}

export async function testSecurityReviewSettings(): Promise<SecurityReviewTest> {
  return unwrap(await api.POST("/api/v1/security/review-settings/test"));
}

/** Questions from Telegram, newest first. */
export const securityQuestionsQuery = (page: { limit: number; offset: number }) =>
  queryOptions({
    queryKey: ["security", "questions", page],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/questions", { params: { query: { limit: page.limit, offset: page.offset } }, signal })),
    placeholderData: keepPreviousData,
    retry: false,
    refetchInterval: (q) => (reviewIsRunning(q.state.data?.questions[0]) ? REVIEW_POLL_MS : false),
  });

/** One question with what was sent for it; an audit event, like securityReviewQuery. */
export const securityQuestionQuery = (id: string) =>
  queryOptions({
    queryKey: ["security-question", id],
    queryFn: async () => unwrap(await api.GET("/api/v1/security/questions/{id}", { params: { path: { id } } })),
    staleTime: Infinity,
    gcTime: 0,
    refetchInterval: false,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
    meta: { autoRefresh: false },
  });

export const securityReviewNotesQuery = () =>
  queryOptions({
    queryKey: ["security", "review-notes"],
    queryFn: async ({ signal }) => unwrap(await api.GET("/api/v1/security/review-notes", { signal })),
    retry: false,
  });

/** Adds a note, or changes the one with the id. */
export async function saveSecurityReviewNote(input: SecurityReviewNoteInput, id?: string): Promise<SecurityReviewNote> {
  if (id) return unwrap(await api.PUT("/api/v1/security/review-notes/{id}", { params: { path: { id } }, body: input }));
  return unwrap(await api.POST("/api/v1/security/review-notes", { body: input }));
}

export async function deleteSecurityReviewNote(id: string): Promise<void> {
  expectOk(await api.DELETE("/api/v1/security/review-notes/{id}", { params: { path: { id } } }));
}
