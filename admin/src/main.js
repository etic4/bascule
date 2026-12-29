import "../../bascule/ui/static/app.css";
import App from "./App.svelte";
import { mount } from "svelte";
import { migrateLegacyStorage } from "./lib/legacyStorage.js";

migrateLegacyStorage(localStorage);

const app = mount(App, {
  target: document.getElementById("app"),
});

export default app;
