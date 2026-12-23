import { svelte } from "@sveltejs/vite-plugin-svelte";
import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "vite";

// https://vite.dev/config/
export default defineConfig({
  plugins: [svelte(), tailwindcss()],
  build: {
    rollupOptions: {
      // manifest.json names background.js, so no hash in the file names
      input: { popup: "popup.html", background: "src/background.ts" },
      output: { entryFileNames: "[name].js" },
    },
  },
});
