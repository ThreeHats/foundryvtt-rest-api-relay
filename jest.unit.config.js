// Unit tests for pure helpers — no Foundry, no relay, no docker.
//
// Separate from jest.config.js because that one wires globalSetup/globalTeardown
// which stand up and pair the integration stack; a test of a pure function
// shouldn't need a running Foundry to execute.
module.exports = {
  preset: 'ts-jest',
  testEnvironment: 'node',
  roots: ['<rootDir>/tests/unit'],
  testMatch: ['**/?(*.)+(spec|test).ts'],
  transform: {
    '^.+\\.ts$': ['ts-jest', { tsconfig: 'tsconfig.json' }],
  },
  moduleFileExtensions: ['ts', 'tsx', 'js'],
};
