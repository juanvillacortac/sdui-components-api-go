<script lang="ts">
  interface VerticalSpacerProps {
    meta?: {
      height?: number;
    };
  }
  let props: VerticalSpacerProps = $props();
</script>

<div class="flex w-full" style:min-height="{props.meta?.height || 0}px"></div>
