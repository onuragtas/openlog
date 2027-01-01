// The package list as it reaches openlog: one record per start, and none when it is switched off.
import assert from 'node:assert/strict';
import { test } from 'node:test';
import { start } from '../../src/index';
import { startCapture } from '../helpers/otlp';

for (const on of [true, false]) {
  test(`reportPackages: ${on}`, async () => {
    const cap = await startCapture();
    const agent = start({ endpoint: cap.url, licenseKey: 'k', serviceName: 'pkgs', reportPackages: on, runtimeMetrics: false }, { env: {}, packagesDelayMs: 1 });
    try {
      // Long enough for the list to have been read; the record leaves with the flush.
      await new Promise((r) => setTimeout(r, 1500));
      await agent.forceFlush();
      const records = cap.logs.filter((l) => l.eventName === 'app.packages');
      assert.equal(records.length, on ? 1 : 0);
      if (!on) return;
      assert.equal(records[0].attributes['app.packages.ecosystem'], 'npm');
      assert.equal(records[0].resource['service.name'], 'pkgs');
      const list = JSON.parse(String(records[0].body)) as [string, string, number?][];
      const api = list.find(([name]) => name === '@opentelemetry/api');
      assert.deepEqual(api?.slice(1), ['1.9.1', 1]);
      assert.ok(list.every(([name, version]) => name && version && !name.startsWith('/')));
    } finally {
      await agent.shutdown();
      await cap.close();
    }
  });
}
