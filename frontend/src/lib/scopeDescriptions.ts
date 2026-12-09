/** The scope picker groups. A scope that no group names goes in an "Other" group. */
export const scopeGroups: Record<string, string[]> = {
  'Entity': ['entity:read', 'entity:write'],
  'Roll': ['roll:read', 'roll:execute'],
  'Chat': ['chat:read', 'chat:write'],
  'Encounter': ['encounter:read', 'encounter:manage'],
  'Scene': ['scene:read', 'scene:write'],
  'Canvas': ['canvas:read', 'canvas:write'],
  'Effects': ['effects:read', 'effects:write'],
  'Macro': ['macro:list', 'macro:execute', 'macro:write'],
  'User': ['user:read', 'user:write'],
  'File System': ['file:read', 'file:write'],
  'Structure': ['structure:read', 'structure:write'],
  'Sheet': ['sheet:read', 'sheet:interact'],
  'Playlist': ['playlist:control'],
  'World': ['world:info', 'world:control', 'clients:read', 'environment:export'],
  'Players': ['player:interact'],
  'Events': ['events:subscribe', 'webhooks:manage'],
  'Search': ['search'],
  'Session': ['session:manage'],
  'D&D 5e': ['dnd5e:read', 'dnd5e:write'],
  'Advanced': ['execute-js'],
};

/** The scope groups to show. The Session group shows when the relay runs
 *  headless sessions, or when the key holds session:manage. */
export function scopeGroupsToShow(headless: boolean, held: string[]): [string, string[]][] {
  const showSession = headless || held.includes('session:manage');
  return Object.entries(scopeGroups).filter(([name]) => name !== 'Session' || showSession);
}

/** The unique values of ActionToScopeRequired in scopes.go: the scopes that a
 *  remote request can use. An action that the map does not list is denied
 *  whatever this list holds. */
export const ALL_SCOPES = [
  'entity:read', 'entity:write',
  'roll:read', 'roll:execute',
  'chat:read', 'chat:write',
  'encounter:read', 'encounter:manage',
  'macro:list', 'macro:execute', 'macro:write',
  'scene:read', 'scene:write',
  'canvas:read', 'canvas:write',
  'user:read', 'user:write',
  'file:read', 'file:write',
  'structure:read', 'structure:write',
  'effects:read', 'effects:write',
  'sheet:read',
  'dnd5e:read', 'dnd5e:write',
  'playlist:control',
  'world:info', 'world:control',
  'environment:export',
  'player:interact',
  'search',
  'execute-js',
];

/** Human-readable descriptions for each scope, shown in approval pages. */
export const scopeDescriptions: Record<string, string> = {
  'entity:read':      'Read actors, items, journal pages, roll tables, compendium documents, and their ownership. Also lists the players in the world and reads which tokens are selected.',
  'entity:write':     'Create, change, and delete actors, items, journal pages, roll tables, and compendium indexes. Also sets hit points and ownership.',
  'roll:read':        'Read the roll history and the status of roll requests.',
  'roll:execute':     'Roll dice, roll on roll tables, and ask a player to roll.',
  'chat:read':        'Read chat messages and export the chat log.',
  'chat:write':       'Send chat messages, delete one message, or clear the whole chat log.',
  'encounter:read':   'Read combat encounters and the initiative order.',
  'encounter:manage': 'Start and end encounters, change turn and round, add or remove combatants, and set initiative.',
  'scene:read':       'Read scene data, take a screenshot of a scene, and download the background image of a scene.',
  'scene:write':      'Create, change, and delete scenes, and switch the active scene.',
  'canvas:read':      'Read tokens, walls, and other canvas objects, the current targets, and measured distances.',
  'canvas:write':     'Create, move, and delete canvas objects. Also sets targets, selects tokens, opens and closes doors, adds tokens, pings the canvas, and changes fog of war.',
  'effects:read':     'Read the active effects on actors and tokens.',
  'effects:write':    'Apply and remove active effects on actors and tokens.',
  'macro:list':       'List the macros in the world.',
  'macro:execute':    'Run any macro in the world.',
  'macro:write':      'Create, change, and delete macros.',
  'user:read':        'Read the Foundry user accounts in the world and their roles.',
  'user:write':       'Create, change, and delete Foundry user accounts.',
  'file:read':        'List folders and download files from the Foundry server.',
  'file:write':       'Upload files to the Foundry server.',
  'structure:read':   'Read the folder tree of the world.',
  'structure:write':  'Create and delete folders in the world.',
  'sheet:read':       'Take a screenshot of a character sheet. This is read-only.',
  'sheet:interact':   'Drive a live character sheet: send clicks, drags, and keystrokes to it. Anything a person can do on the sheet, this scope can do.',
  'playlist:control': 'List playlists, play, stop, and skip them, change the volume, and play or stop one sound.',
  'world:info':       'Read world metadata: the world and system name, the Foundry version, the installed modules, every Foundry user account with its name and role, the active scene, and the in-game time.',
  'world:control':    'Pause and resume the game, and set or advance the in-game time and date.',
  'clients:read':     'List the Foundry worlds that your relay account holds, online and offline, with their world, system, and Foundry version.',
  'events:subscribe': 'Subscribe to live game events while the connection stays open.',
  'webhooks:manage':  'Create, change, and delete webhooks. A webhook sends your game events to any URL, and it keeps sending them after the application closes.',
  'search':           'Search the world for actors, items, journals, and other documents.',
  'session:manage':   'Start, list, and stop headless browser sessions. A session logs in to Foundry with your stored credentials.',
  'execute-js':       'Run any JavaScript code inside the Foundry game session. This gives full control of the world.',
  'dnd5e:read':       'Read D&D 5e actor details and concentration status.',
  'dnd5e:write':      'Use the D&D 5e endpoints that change the game: roll checks and saves, take rests, and change items, spells, currency, and experience.',
  'player:interact':  'Ask players a question in Foundry, read their answers, and show images on their screens.',
  'environment:export': 'Export the whole environment: Foundry version, module manifests, and every world setting.',
};

/** Danger details for scopes that warrant an expanded warning,
 *  shown as an alert box beside the normal description. */
export const dangerDetails: Record<string, string> = {
  'sheet:interact':     'A live sheet session has the rights of a Game Master. It can change hit points, delete items, cast spells, and open delete dialogs. Grant it only to an application you trust with your actors.',
  'webhooks:manage':    'A webhook is a lasting destination. It keeps sending your rolls and chat messages to its URL until somebody deletes it. Grant this scope only to an application you trust with a copy of your game events.',
  'execute-js':         'This code can read or change any game data, reach server settings, and send your data out. Grant it only to an application you trust completely.',
  'macro:execute':      'A macro can contain any JavaScript code. Grant this scope only if you trust the application not to run a harmful macro.',
  'macro:write':        'This scope can create a macro that holds any code, and somebody can run that macro later. Grant it only to a fully trusted application.',
  'environment:export': 'The export returns every world setting, and the settings that each third-party module stores. Grant it only to an application you trust with your whole world configuration.',
};
