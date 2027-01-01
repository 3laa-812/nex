import "server-only";
import { z } from "zod";

// Server-only env, validated once at boot. Never import from client code.
const schema = z.object({
  NEX_API_URL: z.url().default("http://localhost:8080"),
  /** The WebSocket gateway, as the browser reaches it. Use wss:// in production. */
  NEX_WS_URL: z.url().default("ws://localhost:8081/v1"),
});

export const env = schema.parse(process.env);
