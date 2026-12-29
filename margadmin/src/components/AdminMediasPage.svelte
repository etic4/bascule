<script>
  import { t } from '../lib/stores/i18n.svelte.js';
  import MediasPanel from './MediasPanel.svelte';
  import Icon from './Icon.svelte';
</script>

<div class="admin-page" style="max-width: none;">
  <h1 class="admin-page-title">
    <Icon name="image" size={20} />
    {t('admin_medias')}
  </h1>
  <MediasPanel />
</div>
