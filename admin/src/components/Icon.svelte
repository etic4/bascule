<script>
  import icons from "../../../bascule/ui/icons.json";
  const { name, size = 18, className = '' } = $props();
</script>

<svg width={size} height={size} viewBox="0 0 24 24" fill="currentColor" class={className} aria-hidden="true">
  {@html icons[name]}
</svg>
