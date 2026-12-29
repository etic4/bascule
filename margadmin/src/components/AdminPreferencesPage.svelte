<script>
  import { t, setLocale, getLocale, availableLocales } from '../lib/stores/i18n.svelte.js';
  import { getThemeState, setTheme, setCustomAccent, resetAccent, getThemes } from '../lib/stores/theme.svelte.js';
  import Icon from './Icon.svelte';

  const themeState = getThemeState();
  const themes = getThemes();

  function handleColorInput(e) {
    setCustomAccent(e.target.value);
  }
</script>

<div class="admin-page">
  <h1 class="admin-page-title">
    <Icon name="settings-3" size={20} />
    {t('admin_preferences')}
  </h1>

  <div class="prefs-section">
    <div class="prefs-label">{t('language')}</div>
    <select value={getLocale()} onchange={(e) => setLocale(e.target.value)} class="pref-select">
      {#each availableLocales as loc}
        <option value={loc.code}>{loc.name}</option>
      {/each}
    </select>
  </div>

  <div class="prefs-section">
    <div class="prefs-label">{t('theme_section')}</div>
    <div class="theme-cards">
      {#each themes as theme}
        <button
          class="theme-card"
          class:active={themeState.currentTheme === theme.id}
          onclick={() => setTheme(theme.id)}
        >
          <span class="theme-swatch" style="background: {theme.defaultAccent}"></span>
          <span class="theme-name">{t(theme.labelKey)}</span>
        </button>
      {/each}
    </div>
  </div>

  <div class="prefs-section">
    <div class="prefs-label">{t('theme_accent_color')}</div>
    <div class="accent-row">
      {#each themes.find(th => th.id === themeState.currentTheme).presets as preset}
        <button
          class="accent-preset"
          class:active={themeState.effectiveAccent === preset}
          style="background: {preset}"
          onclick={() => setCustomAccent(preset)}
          title={preset}
        ></button>
      {/each}
      <label class="accent-custom" title={t('theme_accent_custom')}>
        <input type="color" value={themeState.effectiveAccent} oninput={handleColorInput} />
        <Icon name="font-size" size={16} />
      </label>
      <button class="btn btn-small" onclick={resetAccent}>{t('theme_accent_reset')}</button>
    </div>
  </div>
</div>

<style>
  .pref-select {
    padding: 6px 10px;
    border: 1px solid var(--border);
    border-radius: var(--radius);
    background: var(--bg);
    color: var(--text);
    font-size: var(--font-size-sm);
    font-family: inherit;
    cursor: pointer;
  }

  .prefs-section {
    margin-bottom: 20px;
  }

  .prefs-section:last-child {
    margin-bottom: 0;
  }

  .prefs-label {
    font-size: var(--font-size-sm);
    font-weight: var(--font-weight-semibold);
    color: var(--text-secondary);
    margin-bottom: 10px;
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }

  .theme-cards {
    display: flex;
    gap: 10px;
  }

  .theme-card {
    flex: 1;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    padding: 14px 12px;
    border: 2px solid var(--border);
    border-radius: var(--radius-lg);
    background: var(--bg);
    cursor: pointer;
    transition: all var(--transition-fast);
    font-family: inherit;
    font-size: var(--font-size-sm);
    font-weight: var(--font-weight-medium);
    color: var(--text);
  }

  .theme-card:hover {
    border-color: var(--border-hover);
    background: var(--bg-hover);
  }

  .theme-card.active {
    border-color: var(--accent);
    background: var(--accent-subtle);
  }

  .theme-swatch {
    width: 32px;
    height: 32px;
    border-radius: var(--radius);
    flex-shrink: 0;
  }

  .theme-name {
    white-space: nowrap;
  }

  .accent-row {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .accent-preset {
    width: 28px;
    height: 28px;
    border-radius: 50%;
    border: 2px solid transparent;
    cursor: pointer;
    transition: all var(--transition-fast);
    padding: 0;
  }

  .accent-preset:hover {
    transform: scale(1.15);
  }

  .accent-preset.active {
    border-color: var(--text);
    box-shadow: 0 0 0 2px var(--bg), 0 0 0 4px var(--text);
  }

  .accent-custom {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 28px;
    height: 28px;
    border-radius: 50%;
    border: 1px solid var(--border);
    cursor: pointer;
    position: relative;
    overflow: hidden;
    color: var(--text-tertiary);
    transition: all var(--transition-fast);
  }

  .accent-custom:hover {
    border-color: var(--border-hover);
    color: var(--text);
  }

  .accent-custom input[type="color"] {
    position: absolute;
    inset: 0;
    opacity: 0;
    cursor: pointer;
    width: 100%;
    height: 100%;
  }
</style>
