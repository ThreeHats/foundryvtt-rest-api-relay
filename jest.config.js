// The integration suite: a live relay, a live Foundry, one shared world.
//
// Run it through `pnpm test` (scripts/runTestsInOrder.ts), which adds the
// sequencer. Jest's own discovery order would run the suites before the ones
// that create the world state they read.
//
// Unit tests use jest.unit.config.js, which needs none of this.
module.exports = {
  preset: 'ts-jest',
  testEnvironment: 'node',
  roots: ['<rootDir>/tests'],
  testMatch: [
    '**/__tests__/**/*.ts',
    '**/?(*.)+(spec|test).ts'
  ],
  // tests/billing and tests/proxy have their own configs (jest.billing.config.js,
  // jest.proxy.config.js) and their own stacks.
  testPathIgnorePatterns: ['/tests/unit/', '/tests/billing/', '/tests/proxy/'],
  transform: {
    '^.+\\.ts$': ['ts-jest', {
      tsconfig: 'tsconfig.json'
    }],
  },
  collectCoverageFrom: [
    'tests/**/*.ts',
    '!tests/**/*.d.ts'
  ],
  coverageDirectory: 'coverage',
  coverageReporters: ['text', 'lcov', 'html', 'json'],
  globalSetup: '<rootDir>/tests/globalSetup.ts',
  globalTeardown: '<rootDir>/tests/globalTeardown.ts',
  setupFilesAfterEnv: ['<rootDir>/tests/setup.ts'],
  testTimeout: 120000, // 2 minutes timeout for integration tests
  maxWorkers: 1,     // One file at a time: the suites share one world
  maxConcurrency: 1, // One test at a time inside a file, for the same reason
  verbose: true,
  forceExit: true, // A held-open WebSocket or SSE stream would hang the run
  detectOpenHandles: false, // Axios keep-alive warnings are expected, not leaks
  reporters: [
    'default',
    ['jest-junit', {
      outputDirectory: './test-results',
      outputName: 'junit.xml',
      classNameTemplate: '{classname}',
      titleTemplate: '{title}',
      ancestorSeparator: ' › ',
      usePathForSuiteName: true
    }],
    ['jest-html-reporter', {
      pageTitle: 'Foundry REST API Test Report',
      outputPath: './test-results/test-report.html',
      includeFailureMsg: true,
      includeConsoleLog: true,
      theme: 'darkTheme',
      logo: '',
      dateFormat: 'yyyy-mm-dd HH:MM:ss',
      sort: 'status',
      executionTimeWarningThreshold: 5
    }]
  ],
  moduleFileExtensions: ['ts', 'tsx', 'js']
};