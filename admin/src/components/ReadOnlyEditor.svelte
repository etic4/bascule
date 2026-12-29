<script>
  import { createReadOnlyEditor } from "../../../bascule/ui/static/editor/setup.js";
  import { parseMarkdown } from "../../../bascule/ui/static/editor/markdown.js";

  let { body = "" } = $props();
  let el = $state(null);

  $effect(() => {
    if (!el || !body) return;
    const view = createReadOnlyEditor(el, parseMarkdown(body));
    return () => view.destroy();
  });
</script>

<div class="editor-container readonly">
  <div bind:this={el}></div>
</div>
