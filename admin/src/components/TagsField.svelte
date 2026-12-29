<script>
  import { t } from "../lib/stores/i18n.svelte.js";

  let { value = [], options = [], onchange } = $props();

  let inputText = $state("");
  let showSuggestions = $state(false);
  let inputEl = $state(null);

  let filteredOptions = $derived.by(() => {
    const current = new Set(value);
    const query = inputText.toLowerCase().trim();
    return options
      .filter(opt => !current.has(opt.value))
      .filter(opt => !query || opt.value.toLowerCase().includes(query));
  });

  function addTag(tag) {
    if (!value.includes(tag)) {
      onchange([...value, tag]);
    }
    inputText = "";
    showSuggestions = false;
    inputEl?.focus();
  }

  function removeTag(tag) {
    onchange(value.filter(t => t !== tag));
  }

  function handleKeydown(e) {
    if (e.key === "Enter") {
      e.preventDefault();
      const trimmed = inputText.trim();
      if (trimmed) {
        addTag(trimmed);
      }
    } else if (e.key === "Backspace" && !inputText && value.length > 0) {
      removeTag(value[value.length - 1]);
    } else if (e.key === "Escape") {
      showSuggestions = false;
    }
  }

  function handleFocus() {
    showSuggestions = true;
  }

  function handleBlur() {
    // Delay to allow click on suggestion
    setTimeout(() => { showSuggestions = false; }, 150);
  }
</script>

<div class="tags-field">
  <div class="tags-chips">
    {#each value as tag}
      <span class="tag-chip">
        {tag}
        <button type="button" class="tag-remove" onclick={() => removeTag(tag)}>&times;</button>
      </span>
    {/each}
    <input
      bind:this={inputEl}
      type="text"
      class="tag-input"
      placeholder={t('tags_placeholder')}
      bind:value={inputText}
      onkeydown={handleKeydown}
      onfocus={handleFocus}
      onblur={handleBlur}
    />
  </div>
  {#if showSuggestions && filteredOptions.length > 0}
    <ul class="tags-suggestions">
      {#each filteredOptions as opt}
        <li>
          <button type="button" onmousedown={() => addTag(opt.value)}>
            {opt.label}
          </button>
        </li>
      {/each}
    </ul>
  {/if}
</div>

<style>
  .tags-field {
    position: relative;
  }

  .tags-chips {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
    align-items: center;
    padding: 4px 6px;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg);
    min-height: 32px;
    cursor: text;
  }

  .tags-chips:focus-within {
    border-color: var(--accent);
  }

  .tag-chip {
    display: inline-flex;
    align-items: center;
    gap: 2px;
    padding: 2px 8px;
    border: 1px solid var(--border);
    border-radius: 12px;
    font-size: 0.85em;
    color: var(--fg);
    background: transparent;
    white-space: nowrap;
  }

  .tag-remove {
    all: unset;
    cursor: pointer;
    font-size: 1em;
    line-height: 1;
    opacity: 0.6;
    padding: 0 2px;
  }

  .tag-remove:hover {
    opacity: 1;
  }

  .tag-input {
    all: unset;
    flex: 1;
    min-width: 80px;
    font-size: 0.9em;
    padding: 2px 0;
  }

  .tags-suggestions {
    position: absolute;
    top: 100%;
    left: 0;
    right: 0;
    margin: 2px 0 0;
    padding: 0;
    list-style: none;
    border: 1px solid var(--border);
    border-radius: 4px;
    background: var(--bg);
    max-height: 160px;
    overflow-y: auto;
    z-index: 10;
    box-shadow: 0 2px 8px rgba(0,0,0,0.1);
  }

  .tags-suggestions li button {
    all: unset;
    display: block;
    width: 100%;
    padding: 6px 10px;
    cursor: pointer;
    font-size: 0.9em;
    box-sizing: border-box;
  }

  .tags-suggestions li button:hover {
    background: var(--hover-bg, rgba(0,0,0,0.05));
  }
</style>
