import { INFERENCE_PROCEDURES } from "../constants"
import { CALL_ERROR, CALL_SUCCESS } from "../../observability/constants"
import { getTelemetry } from "../../observability/observability"
import type { AnalyzeDocumentInput, InferenceAnalyzeEvent } from "../types"
import { client, toUsersServiceError } from "./transport"

export async function* analyzeDocument(
  sessionId: string,
  input: AnalyzeDocumentInput,
  signal?: AbortSignal,
): AsyncGenerator<InferenceAnalyzeEvent> {
  const telemetry = getTelemetry()
  const startedAt = performance.now()
  let completed = false
  try {
    for await (const event of client.stream<InferenceAnalyzeEvent>(
      `${INFERENCE_PROCEDURES}/AnalyzeDocument`,
      { text: input.text, modelId: input.modelId },
      { "X-Session-Id": sessionId },
      signal,
    )) {
      yield event
    }
    completed = true
  } catch (error) {
    throw toUsersServiceError(error)
  } finally {
    telemetry.recordAnalysis(
      input.modelId,
      completed ? CALL_SUCCESS : CALL_ERROR,
      performance.now() - startedAt,
    )
  }
}
