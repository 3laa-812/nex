// Typed messages: a missing or misspelled key fails `pnpm typecheck`.
import type messages from "../../../messages/en.json";

declare module "next-intl" {
  interface AppConfig {
    Messages: typeof messages;
  }
}
