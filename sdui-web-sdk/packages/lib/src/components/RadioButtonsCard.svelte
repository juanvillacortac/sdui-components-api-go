<script lang="ts">
  import { untrack, type ComponentProps } from "svelte";
  import RadioButton from "./base/RadioButton.svelte";
  import type {
    BottomSheetMeta,
    LabelMeta,
    RadioButtonOption,
  } from "./base/types";
  import ComponentTitle from "./base/ComponentTitle.svelte";
  import getWebviewContext from "../context.svelte";
  import LabelList from "./base/LabelList.svelte";

  let ctx = getWebviewContext();

  interface RadioButtonCardMeta {
    id?: string;
    title?: { meta: LabelMeta };
    bottomSheet?: BottomSheetMeta;
    cardContent?: {
      title?: { meta: LabelMeta };
      labelList?: ComponentProps<typeof LabelList>["labelList"];
      options?: RadioButtonOption[];
    };
  }

  let { id, title, cardContent, bottomSheet }: RadioButtonCardMeta = $props();

  function getDefault() {
    return cardContent?.options?.find((option) => option.isSelected)?.id || "";
  }

  let selected: string | undefined = $state(getDefault());

  $effect(() => {
    if (!id || !cardContent?.options?.length) {
      return;
    }
    const value = selected || untrack(() => getDefault());
    untrack(() => {
      ctx.params[id] = {
        valid: !!selected,
        value,
      };
    });
  });

  let borderColor = $derived.by(() => {
    let borderColor = ctx.webviewData.accent_color;
    if (cardContent?.options?.length) {
      borderColor =
        cardContent?.options[0].label?.meta?.textColor || borderColor;
    }
    return borderColor;
  });
</script>

<div class="flex flex-col w-full space-y-4">
  <ComponentTitle {title} {bottomSheet} />
  <div
    class="p-16px rounded-8px border bg-white flex shadow-md space-y-4 flex flex-col"
    style="border-color: {borderColor}"
  >
    <ComponentTitle title={cardContent?.title} />
    <div class="flex flex-col space-y-4 w-full">
      {#if cardContent?.labelList?.labels?.length}
        <div class="flex flex-col space-y-1 w-full">
          <LabelList {...cardContent} />
        </div>
      {/if}
      <div class="w-full flex justify-end">
        {#if id}
          <RadioButton
            options={cardContent?.options}
            alignment="right"
            bind:selected
          />
        {:else}
          <RadioButton options={cardContent?.options} alignment="right" />
        {/if}
      </div>
    </div>
  </div>
</div>
