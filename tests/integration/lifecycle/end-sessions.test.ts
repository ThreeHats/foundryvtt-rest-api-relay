/**
 * @description Ends the headless sessions that session-endpoints.test.ts started.
 * @endpoints DELETE /end-session
 */

import { describe, test, expect, afterAll } from '@jest/globals';
import { recordSkip, describeWhen } from '../../helpers/skips';
import { ApiRequestConfig } from '../../helpers/apiRequest';
import { testVariables } from '../../helpers/testVariables';
import { captureExample, appendExamples } from '../../helpers/captureExample';
import { forEachVersion } from '../../helpers/multiVersion';
import { getGlobalVariable } from '../../helpers/globalVariables';
import * as path from 'path';

// With an existing session, skip these tests: the session belongs to the user.
const useExistingSession = process.env.USE_EXISTING_SESSION === 'true';

const capturedExamples: any[] = [];

const describeOrSkip = describeWhen(!useExistingSession, 'End Session',
  'USE_EXISTING_SESSION=true — the session outlives the suite');

describeOrSkip('End Session', () => {
    afterAll(() => {
        // Same output file as session-endpoints.test.ts.
        const outputPath = path.join(__dirname, '../../../docs/examples/session-examples.json');
        appendExamples(capturedExamples, outputPath);
        console.log(`\nAppended ${capturedExamples.length} examples to ${outputPath}`);
    });

    forEachVersion((version, getClientId) => {
        describe(`/end-session (v${version})`, () => {
            test('ends the session; 404 when it is already gone', async () => {
                // session-endpoints.test.ts sets this sessionId.
                const sessionId = getGlobalVariable(version, 'sessionId');
                
                if (!sessionId) {
                    recordSkip('lifecycle', `end-session v${version}`, 'no session was started for this version');
                    return;
                }
                
                const requestConfig: ApiRequestConfig = {
                    url: {
                        raw: '{{baseUrl}}/end-session',
                        host: ['{{baseUrl}}'],
                        path: ['end-session'],
                        query: [
                            {
                                key: 'sessionId',
                                value: sessionId,
                                description: 'The ID of the session to end'
                            }
                        ]
                    },
                    method: 'DELETE',
                    header: [
                        {
                            key: 'x-api-key',
                            value: '{{apiKey}}',
                            type: 'text'
                        }
                    ]
                };

                const captured = await captureExample(
                    requestConfig,
                    testVariables,
                    '/end-session'
                );
                capturedExamples.push(captured);

                // A timeout or an earlier run can already have ended it, thus 404 is valid.
                expect([200, 404]).toContain(captured.response.status);
            });
        });
    });
});