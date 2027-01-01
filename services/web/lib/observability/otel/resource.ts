import type { Resource } from "@opentelemetry/resources"
import { resourceFromAttributes } from "@opentelemetry/resources"
import {
  ATTR_DEPLOYMENT_ENVIRONMENT_NAME,
  ATTR_SERVICE_NAME,
  ATTR_SERVICE_VERSION,
} from "@opentelemetry/semantic-conventions"

import type { ObservabilityInputs } from "./inputs"

export function buildResource(inputs: ObservabilityInputs): Resource {
  return resourceFromAttributes({
    [ATTR_SERVICE_NAME]: inputs.serviceName,
    [ATTR_SERVICE_VERSION]: inputs.serviceVersion,
    [ATTR_DEPLOYMENT_ENVIRONMENT_NAME]: inputs.environmentType,
    "deployment.environment": inputs.environmentType,
  })
}
