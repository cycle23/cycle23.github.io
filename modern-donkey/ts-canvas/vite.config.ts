import { defineConfig } from "vite";

// Serve the repo's shared ../../media directory directly without duplicating files.
export default defineConfig({
  publicDir: "../../media",
});
