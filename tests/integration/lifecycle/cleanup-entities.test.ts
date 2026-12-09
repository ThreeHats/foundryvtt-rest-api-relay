/**
 * @description Deletes every entity that the earlier tests created.
 * @endpoints DELETE /delete (batch cleanup of created entities)
 */

import { describe, test, expect } from '@jest/globals';
import { recordSkip } from '../../helpers/skips';
import { makeRequest, replaceVariables, ApiRequestConfig } from '../../helpers/apiRequest';
import { testVariables, setVariable } from '../../helpers/testVariables';
import { forEachVersion, tryGetClientId } from '../../helpers/multiVersion';
import { getCleanupList, clearCleanupList } from '../../helpers/testEntities';

const skipCleanup = process.env.SKIP_CLEANUP === 'true';

describe('Cleanup Test Entities', () => {
  if (skipCleanup) {
    test.skip('Cleanup skipped (SKIP_CLEANUP=true)', () => {});
    return;
  }

  // Lenient clientId lookup: if the session never started there is nothing to
  // clean up, and throwing would add collateral noise to the session failure.
  forEachVersion((version) => {
    describe(`Cleanup (v${version})`, () => {
      test('deletes every entity the run tracked', async () => {
        const clientId = tryGetClientId(version);
        if (!clientId) {
          recordSkip('cleanup', `entity cleanup v${version}`, 'no connected client for this version');
          return;
        }
        
        setVariable('clientId', clientId);
        
        const uuids = getCleanupList(version);
        
        if (uuids.length === 0) {
          console.log(`ℹ️ No entities to clean up for v${version}`);
          return;
        }
        
        console.log(`\n🧹 Cleaning up ${uuids.length} entities for v${version}...`);
        
        let deleted = 0;
        let alreadyGone = 0;
        let failed = 0;
        
        // Reverse order: a later entity can depend on an earlier one.
        for (const uuid of [...uuids].reverse()) {
          const requestConfig: ApiRequestConfig = {
            url: {
              raw: '{{baseUrl}}/delete',
              host: ['{{baseUrl}}'],
              path: ['delete'],
              query: [
                { key: 'clientId', value: '{{clientId}}' },
                { key: 'uuid', value: uuid }
              ]
            },
            method: 'DELETE',
            header: [
              { key: 'x-api-key', value: '{{apiKey}}', type: 'text' }
            ]
          };
          
          try {
            const resolvedConfig = replaceVariables(requestConfig, testVariables);
            const response = await makeRequest(resolvedConfig);
            
            // An entity a test already deleted (e.g. the 'expendable' actor) is
            // a clean outcome, not a failure. The relay surfaces the module's
            // "Entity not found" as a 400, so a 404 check alone never matches.
            const notFound = response.status === 404
              || (response.status === 400
                  && /not found/i.test(JSON.stringify(response.data ?? '')));

            if (response.status === 200) {
              deleted++;
            } else if (notFound) {
              alreadyGone++;
              console.log(`  ○ Already gone: ${uuid}`);
            } else {
              failed++;
              console.warn(`  ✗ Failed to delete ${uuid}: ${response.status}`);
            }
          } catch (error) {
            failed++;
            console.warn(`  ✗ Error deleting ${uuid}: ${error}`);
          }
        }
        
        clearCleanupList(version);
        
        console.log(`\n✅ Cleanup complete for v${version}:`);
        console.log(`   Deleted: ${deleted}`);
        console.log(`   Already gone: ${alreadyGone}`);
        if (failed > 0) {
          console.log(`   Failed: ${failed}`);
        }
        
        expect(failed).toBe(0);
      }, 60000); // the list can hold many entities
    });
  });
});
