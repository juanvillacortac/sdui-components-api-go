<script lang="ts">
  import Label from "./Label.svelte";
  import type { LabelMeta } from "./types";

  interface LabelListProps {
    labelList?: {
      labels?: {
        label?: { meta?: LabelMeta };
      }[];
      symbol?: string;
      symbolColor?: string;
    };
    padded?: boolean;
  }
  let { labelList, padded }: LabelListProps = $props();
</script>

{#each labelList?.labels || [] as label}
  <div class="flex" class:pl4={padded}>
    {#if labelList?.symbol}
      <Label
        class="mr2 !w-auto"
        text={labelList?.symbol}
        textColor={labelList?.symbolColor}
        textAlignment="left"
        element="span"
      />
    {/if}
    <span>
      <Label {...label.label?.meta} textAlignment="left" />
    </span>
  </div>
{/each}
