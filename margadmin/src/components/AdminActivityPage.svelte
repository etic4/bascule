<script>
  import { t } from '../lib/stores/i18n.svelte.js';
  import ActivityList from './ActivityList.svelte';
  import Icon from './Icon.svelte';

  const { onFileClick = null } = $props();
</script>

<div class="admin-page">
  <h1 class="admin-page-title">
    <Icon name="time" size={20} />
    {t('admin_activity')}
  </h1>
  <ActivityList onFileClick={onFileClick} />
</div>
