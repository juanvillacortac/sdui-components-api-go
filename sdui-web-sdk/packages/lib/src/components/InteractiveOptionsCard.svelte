<script lang="ts">
  import { untrack } from "svelte";
  import Card from "./base/Card.svelte";
  import type { CardMeta, LabelMeta, RadioButtonOption } from "./base/types";
  import getWebviewContext from "../context.svelte";
  import Label from "./base/Label.svelte";
  import RadioButton from "./base/RadioButton.svelte";

  const ctx = getWebviewContext();

  let {
    id,
    expandableCard,
  }: {
    id?: string;
    expandableCard?: CardMeta & {
      optionsTitle?: {
        meta?: LabelMeta;
      };
      description?: {
        meta?: LabelMeta;
      };
      options?: RadioButtonOption[];
      leftIcon?: {
        icon?: {
          defaultIcon?: string;
        };
      };
    };
  } = $props();

  let selected: string = $state("");

  $effect(() => {
    if (!id || !expandableCard?.options?.length) {
      return;
    }
    const valid = !!selected;
    const value = selected;
    ctx.params[id] = {
      valid,
      value,
    };
  });
</script>

<Card
  {...expandableCard}
  iconUrl={expandableCard?.leftIcon?.icon?.defaultIcon}
  isValid={!!selected}
  expandable
>
  <div class="flex flex-col w-full space-y-4">
    {#if expandableCard?.optionsTitle?.meta}
      <Label {...expandableCard.optionsTitle.meta} />
    {/if}

    {#if expandableCard?.options}
      <RadioButton
        options={expandableCard?.options}
        alignment="right"
        bind:selected
      />
    {/if}
    {#if expandableCard?.description?.meta}
      <Label {...expandableCard.description.meta} />
    {/if}
  </div>
</Card>
