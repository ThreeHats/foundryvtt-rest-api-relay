// The billing tests: the Stripe paths of the relay, against a relay in Docker.
//
// Run them through `pnpm test:billing` (scripts/test-billing.sh), which starts
// the stack and sets the BILLING_* variables. They need no Foundry, no
// .env.test and no global setup, thus they have their own config. The
// integration config (jest.config.js) ignores tests/billing.
module.exports = {
  preset: 'ts-jest',
  testEnvironment: 'node',
  roots: ['<rootDir>/tests/billing'],
  testMatch: ['**/?(*.)+(spec|test).ts'],
  transform: {
    '^.+\\.ts$': ['ts-jest', { tsconfig: 'tsconfig.json' }],
  },
  testTimeout: 180000,
  maxWorkers: 1, // One file at a time: the files share one relay and one log
  verbose: true,
  forceExit: true,
  moduleFileExtensions: ['ts', 'tsx', 'js'],
};
