import { defineConfig } from "vite";

export default defineConfig({
  server: {
    port: 5173,
    proxy: {
      "/user": {
        target: "http://127.0.0.1:8080",
        rewrite: (path) => path.replace(/^\/user/, ""),
      },
      "/url": {
        target: "http://127.0.0.1:8090",
        rewrite: (path) => path.replace(/^\/url/, ""),
      },
    },
  },
});
