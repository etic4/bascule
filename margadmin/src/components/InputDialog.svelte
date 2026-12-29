<!-- svelte-ignore a11y_click_events_have_key_events a11y_no_static_element_interactions -->
<script>
  import { t } from "../lib/stores/i18n.svelte.js";

  const { message, placeholder = "", onSubmit, onCancel } = $props();
  let inputValue = $state("");
  let inputEl = $state(null);

  $effect(() => { inputEl?.focus(); });
</script>

<div class="dialog-overlay" onclick={(e) => { if (e.target === e.currentTarget) onCancel?.(); }}>
  <div class="dialog">
    <h2>{message}</h2>
    <div class="form-group">
      <input type="text" bind:this={inputEl} bind:value={inputValue}
        placeholder={placeholder}
        onkeydown={(e) => { if (e.key === 'Enter' && inputValue) onSubmit(inputValue); if (e.key === 'Escape') onCancel?.(); }}
      />
    </div>
    <div class="dialog-actions">
      <button class="btn" onclick={onCancel}>{t('cancel')}</button>
      <button class="btn btn-primary" onclick={() => { if (inputValue) onSubmit(inputValue); }}>{t('ok')}</button>
    </div>
  </div>
</div>
