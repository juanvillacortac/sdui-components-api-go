<script lang="ts">
  import Label from "./base/Label.svelte";
  import type { LabelMeta } from "./base/types";

  let props: {
    label?: { meta: LabelMeta; paddingLeft?: number; paddingRight?: number };
  } = $props();
  let propsObj = {
    ...props.label?.meta,
    paddingLeft: props.label?.paddingLeft,
    paddingRight: props.label?.paddingRight,
  };
</script>

<Label {...propsObj} />
