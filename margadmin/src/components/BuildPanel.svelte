<script>
  import { margoBuild } from "../lib/api.js";
  import { t } from "../lib/stores/i18n.svelte.js";

  let output = $state("");
  let building = $state(false);
  let visible = $state(false);

  export function toggle() {
    visible = !visible;
  }

  async function handleBuild() {
    building = true;
    output = t('build_in_progress');
    try {
      const result = await margoBuild();
      output = result;
    } catch (e) {
      output = t('error_prefix', { msg: e });
    } finally {
      building = false;
    }
  }
</script>

{#if visible}
  <div class="panel">
    <div class="panel-title">{t('build_site')}</div>
    <button class="btn btn-primary" onclick={handleBuild} disabled={building}>
      {building ? t('building') : t('build')}
    </button>
    {#if output}
      <pre class="panel-output">{output}</pre>
    {/if}
  </div>
{/if}
