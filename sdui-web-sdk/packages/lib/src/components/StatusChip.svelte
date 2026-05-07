<script lang="ts">
  import StatusChipComp from "./base/StatusChip.svelte";
  import type { StatusChip } from "./base/types";

  let props: {
    status: StatusChip;
  } = $props();
</script>

<StatusChipComp {...props.status} />
