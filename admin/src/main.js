import "../../bascule/ui/static/app.css";
import App from "./App.svelte";
import { mount } from "svelte";
import { setCookie } from "./lib/cookies.js";

// Pour les dates écrites par le serveur
setCookie("bascule_tz", Intl.DateTimeFormat().resolvedOptions().timeZone);

const app = mount(App, {
  target: document.getElementById("app"),
});

export default app;
