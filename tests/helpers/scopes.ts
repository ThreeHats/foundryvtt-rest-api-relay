/**
 * Every scope the relay defines, as the test key requests them. Hand-copied
 * from model.AllScopes; tests/unit/drift-guards.test.ts fails when they drift.
 */
export const ALL_SCOPES = [
  'entity:read', 'entity:write', 'roll:read', 'roll:execute',
  'chat:read', 'chat:write', 'encounter:read', 'encounter:manage',
  'macro:list', 'macro:execute', 'macro:write', 'scene:read', 'scene:write',
  'canvas:read', 'canvas:write', 'effects:read', 'effects:write',
  'user:read', 'user:write', 'file:read', 'file:write',
  'playlist:control', 'world:info', 'world:control', 'clients:read',
  'sheet:read', 'sheet:interact',
  'events:subscribe', 'webhooks:manage', 'session:manage', 'execute-js',
  'search', 'structure:read', 'structure:write', 'dnd5e:read', 'dnd5e:write',
  'player:interact',
  'environment:export',
];
