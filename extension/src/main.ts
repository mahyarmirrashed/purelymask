import { mount } from "svelte";
import "./app.css";
import App from "./App.svelte";

Object.assign(globalThis, { browser: globalThis.browser ?? chrome });

const app = mount(App, {
  target: document.getElementById("app")!,
});

export default app;
