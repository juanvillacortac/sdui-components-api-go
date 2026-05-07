<script lang="ts">
  import Label from "./base/Label.svelte";
  import type { LabelMeta } from "./base/types";

  let compProps: {
    progressbar: {
      title: { meta: LabelMeta };
      meta: {
        step: number;
        totalSteps: number;
        barColor: string;
        barBackgroundColor: string;
      };
    };
  } = $props();

  let progress = Math.min(
    Math.max(
      (compProps.progressbar.meta.step /
        compProps.progressbar.meta.totalSteps) *
        100,
      0,
    ),
    100,
  );
</script>

<div class="w-full flex flex-col items-center">
  <div
    class="w-11/12 h-3 rounded-full overflow-hidden"
    style="background-color: {compProps.progressbar.meta.barBackgroundColor};"
  >
    <div
      class="h-full rounded-full transition-all duration-300 ease-in-out"
      style="width: {progress}%; background-color: {compProps.progressbar.meta
        .barColor}"
    ></div>
  </div>
  <div class="h-2"></div>
  <Label {...compProps.progressbar.title.meta} />
</div>
