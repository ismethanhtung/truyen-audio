// Stable entry point for npm, Docker and existing development watchers.
import {start} from './backend/main.mjs'
await start()
