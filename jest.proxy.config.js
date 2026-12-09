// The proxy tests: the relay behind Caddy and behind nginx, in Docker.
//
// Run them through `pnpm test:proxy` (scripts/test-proxy.sh), which starts the
// stack and sets the PROXY_* variables. They need no Foundry, no .env.test and
// no global setup, thus they have their own config. The integration config
// (jest.config.js) ignores tests/proxy.
module.exports = {
  preset: 'ts-jest',
  testEnvironment: 'node',
  roots: ['<rootDir>/tests/proxy'],
  testMatch: ['**/?(*.)+(spec|test).ts'],
  transform: {
    '^.+\\.ts$': ['ts-jest', { tsconfig: 'tsconfig.json' }],
  },
  testTimeout: 120000,
  maxWorkers: 1, // One file at a time: the files share the login limit of one relay
  verbose: true,
  forceExit: true,
  moduleFileExtensions: ['ts', 'tsx', 'js'],
};
