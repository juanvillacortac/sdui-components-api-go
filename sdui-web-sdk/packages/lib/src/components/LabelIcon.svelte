<script lang="ts">
  import LabelIcon from "./base/LabelIcon.svelte";
  import type { IconMeta, LabelMeta } from "./base/types";

  let props: {
    labelIcon: {
      paddingLeft?: number;
      paddingRight?: number;
      label: {
        meta: LabelMeta;
      };
      icon: {
        meta: IconMeta;
      };
    };
  } = $props();
  let propsLabelIcon = {
    label: props.labelIcon.label.meta,
    icon: props.labelIcon.icon.meta,
    paddingLeft: props.labelIcon.paddingLeft,
    paddingRight: props.labelIcon.paddingRight,
  };
</script>

<LabelIcon {...propsLabelIcon} />
