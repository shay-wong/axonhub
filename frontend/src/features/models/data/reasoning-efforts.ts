import type { ProviderModel } from './providers.schema';

// Model cards can declare Codex picker modes alongside standard API efforts.
const COMMON_REASONING_EFFORTS = ['none', 'minimal', 'low', 'medium', 'high', 'xhigh', 'max', 'ultra'] as const;
const REASONING_EFFORTS = [...COMMON_REASONING_EFFORTS, 'persistent'] as const;

export type ReasoningEffort = (typeof REASONING_EFFORTS)[number];

export function reasoningEffortsForModel(modelID: string): readonly ReasoningEffort[] {
  return modelID === 'gpt-6.3-astra' ? REASONING_EFFORTS : COMMON_REASONING_EFFORTS;
}

// Check the final ID on submit so typing a temporary ID doesn't erase a selection.
// Other stored levels may be newer than this UI and should round-trip unchanged.
export function reasoningEffortsForSave(modelID: string, efforts: string[] | null | undefined) {
  if (!efforts?.includes('persistent') || reasoningEffortsForModel(modelID).includes('persistent')) return efforts;
  const remaining = efforts.filter((effort) => effort !== 'persistent');
  return remaining.length ? remaining : null;
}

/**
 * Derives the supported levels from a catalog model's `reasoning_options`.
 *
 * Only the `effort` option enumerates levels. A `toggle` or `budget_tokens`
 * option says nothing about which levels the upstream accepts, and most models
 * carry no options at all, so those stay unknown rather than guessed.
 */
export function deriveReasoningEfforts(options: ProviderModel['reasoning_options'], modelID = ''): ReasoningEffort[] | undefined {
  const values = options?.find((option) => option.type === 'effort')?.values?.filter((value): value is string => !!value);
  if (!values?.length) return undefined;

  const efforts = reasoningEffortsForModel(modelID).filter((effort) => values.includes(effort));

  return efforts.length ? efforts : undefined;
}
