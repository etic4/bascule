<script>
  import { t } from '../lib/stores/i18n.svelte.js';
  import { getContentTree } from '../lib/stores/content.svelte.js';
  import Icon from './Icon.svelte';
  import ActivityList from './ActivityList.svelte';

  const { onNavigate = null, onFileNavigate = null } = $props();

  const content = getContentTree();

  let sectionCount = $derived(content.tree?.length ?? 0);
  let pageCount = $derived(
    (content.tree ?? []).reduce((sum, s) => sum + (s.children?.length ?? 0), 0)
  );
</script>

<div class="dashboard">
  <!-- Site info -->
  <div class="dashboard-card">
    <h2 class="dashboard-card-title">
      <Icon name="dashboard" size={18} />
      {t('dashboard_site_info')}
    </h2>
    <div class="site-stats">
      <div class="stat">
        <span class="stat-value">{sectionCount}</span>
        <span class="stat-label">{t('dashboard_sections')}</span>
      </div>
      <div class="stat">
        <span class="stat-value">{pageCount}</span>
        <span class="stat-label">{t('dashboard_pages')}</span>
      </div>
    </div>
  </div>

  <!-- Activity (3 dernières) -->
  <div class="dashboard-card">
    <h2 class="dashboard-card-title">
      <Icon name="time" size={18} />
      {t('dashboard_activity')}
    </h2>
    <ActivityList limit={3} onFileClick={onFileNavigate} />
    <button class="btn btn-small activity-more" onclick={() => onNavigate?.('admin:activity')}>
      {t('dashboard_show_more')}
    </button>
  </div>
</div>

<style>
  .dashboard {
    padding: 24px;
    overflow-y: auto;
    height: 100%;
    display: flex;
    flex-wrap: wrap;
    gap: 20px;
    align-content: flex-start;
  }

  .dashboard-card {
    border: 1px solid var(--border);
    border-radius: var(--radius-lg);
    padding: 20px;
    flex: 0 1 calc(50% - 10px);
    min-width: 300px;
  }

  .dashboard-card-title {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: var(--font-size-base);
    font-weight: var(--font-weight-semibold);
    margin-bottom: 16px;
  }

  .site-stats {
    display: flex;
    gap: 32px;
  }

  .stat {
    display: flex;
    flex-direction: column;
    align-items: center;
  }

  .stat-value {
    font-size: 2rem;
    font-weight: var(--font-weight-semibold);
    color: var(--accent);
    line-height: 1;
  }

  .stat-label {
    font-size: var(--font-size-sm);
    color: var(--text-secondary);
    margin-top: 4px;
  }

  .activity-more {
    margin-top: 8px;
  }
</style>
