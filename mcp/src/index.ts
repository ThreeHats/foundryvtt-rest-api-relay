#!/usr/bin/env node
import { runServer } from "./server.js";

runServer().catch((error) => {
  console.error("[foundryvtt-relay-mcp] fatal:", error);
  process.exit(1);
});
