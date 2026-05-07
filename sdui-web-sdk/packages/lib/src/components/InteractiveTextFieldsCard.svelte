<script lang="ts">
  import { untrack } from "svelte";
  import Card from "./base/Card.svelte";
  import TextField from "./base/TextField.svelte";
  import type { CardMeta, TextfieldMeta } from "./base/types";
  import getWebviewContext from "../context.svelte";

  const ctx = getWebviewContext();

  let {
    id,
    expandableCard,
    icon,
  }: {
    id?: string;
    icon?: {
      meta?: {
        icon?: string;
      };
    };
    expandableCard?: CardMeta & {
      optionsEditText?: {
        interactiveTextField?: TextfieldMeta & {
          id: string;
        };
      }[];
    };
  } = $props();

  let texts: Record<
    string,
    { valid: boolean; value: string; required: boolean }
  > = $state({});

  $effect.pre(() => {
    untrack(() => {
      (expandableCard?.optionsEditText || []).forEach((item) => {
        if (item.interactiveTextField?.id) {
          texts[item.interactiveTextField.id] = {
            valid: false,
            value: "",
            required: item.interactiveTextField?.required || false,
          };
        }
      });
    });
  });

  let isError = $derived.by(() => {
    let someInvalid = false;
    let someFilled = false;
    for (const item of Object.values(texts)) {
      if (!item.valid) {
        someInvalid = true;
      }
      if (item.value || !item.required) {
        someFilled = true;
      }
    }
    return someFilled && someInvalid;
  });

  let isValid = $derived.by(() => {
    for (const item of Object.values(texts)) {
      if (!item.valid) {
        return false;
      }
    }
    return true;
  });

  $effect(() => {
    if (!id) {
      return;
    }
    let values = [];
    for (const id in texts) {
      values.push({
        id,
        value: texts[id].value || "",
      });
    }
    ctx.params[id] = {
      valid: isValid,
      value: values,
    };
  });
</script>

<Card
  {...expandableCard}
  iconUrl={icon?.meta?.icon}
  {isError}
  {isValid}
  expandable
>
  <div class="flex flex-col w-full space-y-4">
    {#each expandableCard?.optionsEditText || [] as item}
      {#if item.interactiveTextField?.id}
        <TextField
          {...item.interactiveTextField || {}}
          bind:value={texts[item.interactiveTextField?.id].value}
          bind:isValid={texts[item.interactiveTextField?.id].valid}
        />
      {/if}
    {/each}
  </div>
</Card>
