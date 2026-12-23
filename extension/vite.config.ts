import { readFileSync } from "node:fs";

import { svelte } from "@sveltejs/vite-plugin-svelte";
import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "vite";

export default defineConfig(({ mode }) => {
  const { version } = JSON.parse(readFileSync("package.json", "utf8")) as {
    version: string;
  };

  const manifestPath = `manifests/${mode}.json`;
  const manifest = JSON.parse(readFileSync(manifestPath, "utf8"));

  return {
    plugins: [
      svelte(),
      tailwindcss(),
      {
        name: "manifest",
        generateBundle() {
          this.emitFile({
            type: "asset",
            fileName: "manifest.json",
            source: JSON.stringify({ ...manifest, version }, null, 2),
          });
        },
      },
    ],
    build: {
      outDir: `dist/${mode}`,
      rollupOptions: {
        input: { popup: "popup.html", background: "src/background.ts" },
        output: { entryFileNames: "[name].js" },
      },
    },
  };
});
