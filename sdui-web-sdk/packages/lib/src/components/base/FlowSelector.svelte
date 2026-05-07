<script lang="ts">
  import VerticalSpacer from "../VerticalSpacer.svelte";
  import Label from "./Label.svelte";
  import TextField from "./TextField.svelte";
  import type { FlowSelectorMeta } from "./types";

  interface FlowSelectorValue {
    id: string;
    value: boolean;
  }
  interface TextFieldSelectorValue {
    id: string;
    value: {
      value?: string;
      isSelected: boolean;
    };
  }
  type ValueSelector = (FlowSelectorValue | TextFieldSelectorValue)[];
  let defaultSpacer = {
    meta: {
      height: 16,
    },
  };

  const isValidValue = (value: ValueSelector): boolean => {
    let totalSelected = 0;
    value.forEach((item) => {
      if ("value" in item && typeof item.value === "boolean") {
        if (item.value) totalSelected++;
      } else {
        if (item.value.isSelected) totalSelected++;
      }
    });
    return required && totalSelected > 1;
  };

  let type: "selector" | "textSelector" = $state("selector");

  let {
    interactiveSelector,
    required,
    value = $bindable(new Array<FlowSelectorValue | TextFieldSelectorValue>()),
    valid = $bindable(Boolean(required && isValidValue(value))),
  }: FlowSelectorMeta & {
    value: ValueSelector;
    valid: boolean;
  } = $props();

  $effect(() => {
    if (
      interactiveSelector.items.some((item) => {
        return Boolean(item?.interactiveTextField);
      })
    ) {
      type = "textSelector";
    }
  });

  $effect(() => {
    updateValue();
  });

  let items = $state(
    interactiveSelector.items.map((item) => {
      return { ...item, valueTextField: "", validTextField: true };
    }),
  );

  const newFlowSelectorValue = (
    selected: boolean,
    id: string,
    value?: string,
  ): FlowSelectorValue | TextFieldSelectorValue => {
    if (type === "selector")
      return {
        id,
        value: selected,
      };
    return {
      id,
      value: {
        value,
        isSelected: selected,
      },
    };
  };

  const updateValue = () => {
    const valueIn: ValueSelector = [];
    let totalSelected = 0;
    let validIn = true;
    items.forEach((item) => {
      if (item.isSelected) totalSelected++;
      valueIn.push(
        newFlowSelectorValue(item.isSelected, item.id, item.valueTextField),
      );
      validIn = validIn && item.validTextField;
    });
    if (required) validIn = validIn && required && totalSelected > 0;
    valid = validIn;
    value = valueIn;
  };

  const cleanItem = (idx: number) => {
    items[idx].isSelected = false;
    items[idx].valueTextField = "";
    items[idx].validTextField = true;
  };

  const handleClick = (idx: number) => {
    if (!items[idx].isEnabled) return;
    if (interactiveSelector.hasSingleSelection) {
      for (const [i] of items.entries()) {
        if (idx === i) continue;
        cleanItem(i);
      }
    }
    items[idx].isSelected = !items[idx].isSelected;
    if (!items[idx].isSelected) cleanItem(idx);
  };
</script>

{#snippet checkSvg()}
  <svg
    class="min-w-18px"
    width="12"
    height="12"
    viewBox="0 0 18 18"
    fill="none"
    xmlns="http://www.w3.org/2000/svg"
  >
    <path
      fill-rule="evenodd"
      clip-rule="evenodd"
      d="M18 9C18 13.965 13.965 18 9 18C4.035 18 0 13.965 0 9C0 4.035 4.035 0 9 0C13.965 0 18 4.035 18 9ZM16.5 9C16.5 4.8675 13.1325 1.5 9 1.5C4.8675 1.5 1.5 4.8675 1.5 9C1.5 13.1325 4.8675 16.5 9 16.5C13.1325 16.5 16.5 13.1325 16.5 9ZM12.7125 5.32498L13.77 6.38248L7.41001 12.75L4.23001 9.56998L5.28751 8.50498L7.41001 10.6275L12.7125 5.32498Z"
      fill="#06AE49"
    />
  </svg>
{/snippet}

<div class="grid grid-cols-3 gap-2 w-full px-3">
  {#each items as item, idx}
    <div
      class="flex flex-col items-center content-center border-2px border-#DADBDB rounded-8px pa-1"
      class:cursor-not-allowed={!item.isEnabled}
      class:border-#00c1d4={item.isSelected && item.isEnabled}
      role="button"
      tabindex="0"
      onclick={() => handleClick(idx)}
      onkeydown={() => handleClick(idx)}
    >
      <div class="h-5 w-full flex justify-end">
        {#if item.isSelected && item.isEnabled}
          <div class="flex h-full items-center pointer-events-none">
            {@render checkSvg()}
          </div>
        {/if}
      </div>
      <img
        src={item?.icon}
        alt="Icon"
        style="width: 45px; height: 40px;"
        class="inline-block {!item.isSelected || !item.isEnabled
          ? 'filter grayscale opacity-20'
          : ''}"
      />
      <Label {...item.label.meta} />
    </div>
  {/each}
</div>

{#if type === "textSelector"}
  <div class="px-3">
    <VerticalSpacer {...defaultSpacer} />
    {#each items as item}
      {#if item?.interactiveTextField && item.isSelected && item.isEnabled}
        <TextField
          {...item.interactiveTextField}
          bind:value={item.valueTextField}
          bind:isValid={item.validTextField}
        />
        <VerticalSpacer {...defaultSpacer} />
      {/if}
    {/each}
  </div>
{/if}
