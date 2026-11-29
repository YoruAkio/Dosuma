import { defineConfig } from "mygo-cli";

export default defineConfig({
  name: "Dosuma",
  identifier: "com.dosuma.app",
  version: "0.1.0",
  updates: {
    publicKey: "2/sqti0GxDz+owYJMY8z18rhDdFnIRrwZ0cRVM7F+m4=",
    github: process.env.GITHUB_REPOSITORY || "yoruakio/Dosuma",
    privateKey: "~/.config/mygo/update-keys/mygo-update.key",
  },
  // `mygo dev` runs devCommand and loads devUrl; `mygo build` runs
  // buildCommand and embeds frontendDist into the app.
  devUrl: "http://localhost:5173",
  devCommand: "bun run dev:web",
  buildCommand: "bun run build:web",
  frontendDist: "apps/client/dist",
  bindings: "apps/client/src/mygo.ts",
  out: "build",
});
