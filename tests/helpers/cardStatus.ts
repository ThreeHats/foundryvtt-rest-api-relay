/**
 * The unified interactive-card status schema, shared by
 * GET /players/prompt/{promptId} and GET /rolls/request/{rollRequestId}.
 */
import { expect } from '@jest/globals';

export const CARD_STATUS_FIELDS = [
  'id', 'kind', 'status', 'visibility', 'messageId', 'createdAt',
  'expiresAt', 'requested', 'responded', 'detail', 'responses',
] as const;

export const CARD_RESPONSE_FIELDS = [
  'targetId', 'targetName', 'responded', 'respondedBy', 'respondedAt', 'value',
] as const;

/** Assert a status payload carries every unified-schema field. */
export function expectUnifiedCardStatus(data: any): void {
  for (const field of CARD_STATUS_FIELDS) {
    expect(data).toHaveProperty(field);
  }
  expect(['prompt', 'roll-request']).toContain(data.kind);
  expect(['pending', 'answered', 'expired', 'cancelled']).toContain(data.status);
  expect(Array.isArray(data.responses)).toBe(true);
  for (const response of data.responses) {
    for (const field of CARD_RESPONSE_FIELDS) {
      expect(response).toHaveProperty(field);
    }
  }
}
