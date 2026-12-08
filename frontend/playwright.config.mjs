import { defineConfig } from '@playwright/test'

export default defineConfig({
  testDir: './e2e',
  timeout: 45_000,
  expect: { timeout: 12_000 },
  use: {
    baseURL: process.env.JUDGE_E2E_ORIGIN,
    actionTimeout: 10_000,
    ignoreHTTPSErrors: true,
    browserName: 'chromium',
    channel: process.env.JUDGE_CHECK_CHROMIUM_CHANNEL,
  },
})
