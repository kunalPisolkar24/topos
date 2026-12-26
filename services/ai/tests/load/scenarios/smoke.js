import { fail } from "k6";

import { getRuntimeConfig } from "../lib/config.js";
import { negativePayloads, pickFixture } from "../lib/files.js";
import { createExtractMetrics, createNegativeMetrics } from "../lib/metrics.js";
import { checkHealth, postExtract, postNegative } from "../lib/requests.js";

const metrics = createExtractMetrics("docparser_smoke");
const rejections = createNegativeMetrics("docparser_smoke_rejection");

export const options = {
  vus: 1,
  iterations: 1,
  thresholds: {
    
    checks: ["rate==1"],
  },
  tags: {
    service: "ai",
    test_type: "smoke",
  },
};




const SMOKE_PROFILES = ["short.txt", "short.pdf", "short.docx"];




export default function () {
  const config = getRuntimeConfig();

  if (!checkHealth({ baseUrl: config.baseUrl, timeout: config.requestTimeout, scenario: "smoke" })) {
    fail("Smoke health check failed");
  }

  for (const profile of SMOKE_PROFILES) {
    const fixture = pickFixture([profile]);
    const { passed, res } = postExtract({
      baseUrl: config.baseUrl,
      apiKey: config.apiKey,
      fixture,
      timeout: config.requestTimeout,
      metrics,
      scenario: "smoke",
    });
    if (!passed) {
      fail(`Smoke extract failed for ${profile}: status=${res.status}`);
    }
  }

  
  const mixed = pickFixture(config.profiles);
  if (!SMOKE_PROFILES.includes(mixed.profile)) {
    const { passed, res } = postExtract({
      baseUrl: config.baseUrl,
      apiKey: config.apiKey,
      fixture: mixed,
      timeout: config.requestTimeout,
      metrics,
      scenario: "smoke",
    });
    if (!passed) {
      fail(`Smoke extract failed for configured profile ${mixed.profile}: status=${res.status}`);
    }
  }

  for (const payload of negativePayloads()) {
    const { passed, res } = postNegative({
      baseUrl: config.baseUrl,
      apiKey: config.apiKey,
      payload,
      timeout: config.requestTimeout,
      metrics: rejections,
      scenario: "smoke",
    });
    if (!passed) {
      fail(`Smoke case ${payload.case} unexpectedly returned status=${res.status}`);
    }
  }
}
