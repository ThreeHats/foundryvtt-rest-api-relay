const { themes } = require('prism-react-renderer');
const literalTextDirectives = require('./src/remark/literalTextDirectives');
const lightCodeTheme = themes.github;
const darkCodeTheme = themes.dracula;

/** @type {import('@docusaurus/types').Config} */
const config = {
  title: 'FoundryVTT REST API Relay',
  tagline: 'Message relay server for the foundryvtt-rest-api Foundry Module',
  favicon: 'img/favicon.svg',

  url: 'https://foundryrestapi.com',
  baseUrl: '/docs/',
  trailingSlash: false,

  onBrokenLinks: 'warn',
  onBrokenMarkdownLinks: 'warn',

  i18n: {
    defaultLocale: 'en',
    locales: ['en'],
  },

  presets: [
    [
      'classic',
      /** @type {import('@docusaurus/preset-classic').Options} */
      ({
        docs: {
          path: './md',
          routeBasePath: '/',
          sidebarPath: './sidebars.js',
          // Keeps `:uuid` in headings like `GET /journals/:uuid/pages` from
          // being parsed away as an MDX text directive.
          beforeDefaultRemarkPlugins: [literalTextDirectives],
        },
        blog: false,
        theme: {
          customCss: './src/css/custom.css',
        },
      }),
    ],
  ],

  // No doc-generator plugin here on purpose: `pnpm run docs:update` writes the
  // API reference before the build, and a generator that ran again at build
  // time would overwrite the captured test examples.
  plugins: [],

  themeConfig:
    /** @type {import('@docusaurus/preset-classic').ThemeConfig} */
    ({
      image: 'img/social-card.png',
      navbar: {
        title: 'FoundryVTT REST API Relay',
        logo: {
          alt: 'FoundryVTT REST API Relay logo',
          src: 'img/logo.svg',
          srcDark: 'img/logo-dark.svg',
        },
        items: [
          {
            type: 'docSidebar',
            sidebarId: 'tutorialSidebar',
            position: 'left',
            label: 'Documentation',
          },
          {
            to: '/api/',
            label: 'API Reference',
            position: 'left',
          },
          {
            href: 'https://github.com/ThreeHats/foundryvtt-rest-api-relay',
            label: 'GitHub',
            position: 'right',
          },
          {
            href: '/',
            label: '← Dashboard',
            position: 'right',
          },
        ],
      },
      footer: {
        style: 'dark',
        links: [
          {
            title: 'Docs',
            items: [
              {
                label: 'Getting Started',
                to: '/intro',
              },
              {
                label: 'API Reference',
                to: '/api/',
              },
            ],
          },
          {
            title: 'Community',
            items: [
              {
                label: 'Discord',
                href: 'https://discord.gg/U634xNGRAC',
              },
            ],
          },
          {
            title: 'More',
            items: [
              {
                label: 'GitHub',
                href: 'https://github.com/ThreeHats/foundryvtt-rest-api-relay',
              },
            ],
          },
        ],
      },
      prism: {
        theme: lightCodeTheme,
        darkTheme: darkCodeTheme,
      },
      colorMode: {
        defaultMode: 'dark',
        disableSwitch: false,
        respectPrefersColorScheme: false,
      },
      ...(process.env.ALGOLIA_APP_ID && process.env.ALGOLIA_SEARCH_API_KEY
        ? {
            algolia: {
              appId: process.env.ALGOLIA_APP_ID,
              apiKey: process.env.ALGOLIA_SEARCH_API_KEY,
              indexName: process.env.ALGOLIA_INDEX_NAME || 'foundryvtt-rest-api-relay',
              contextualSearch: false,
              searchPagePath: 'search',
            },
          }
        : {}),
    }),
};

export default config;
