<script lang="ts">
  import { untrack, type ComponentProps } from "svelte";
  import type { LabelMeta } from "./base/types";
  import getWebviewContext from "../context.svelte";
  import type { MouseEventHandler } from "svelte/elements";
  import Label from "./base/Label.svelte";
  import { expoOut } from "svelte/easing";
  import { slide } from "svelte/transition";
  import LabelList from "./base/LabelList.svelte";

  const ctx = getWebviewContext();

  interface ProductItem {
    id?: string;
    isSelected?: boolean;
    bodyDescription?: {
      meta?: LabelMeta;
    };
    bodySubtitle?: {
      meta?: LabelMeta;
    };
    bodyTitle?: {
      meta?: LabelMeta;
    };
    headerSubtitle?: {
      meta?: LabelMeta;
    };
    headerSubtitleSelected?: {
      meta?: LabelMeta;
    };
    headerTitle?: {
      meta?: LabelMeta;
    };
    headerTitleSelected?: {
      meta?: LabelMeta;
    };
    icon?: {
      meta?: {
        icon?: string;
      };
    };
    informativeHeadband?: Headband;
  }

  interface Headband {
    content?: {
      labelList?: ComponentProps<LabelList>["labelList"];
      title?: {
        meta?: LabelMeta;
      };
      subtitle?: {
        meta?: LabelMeta;
      };
    };
    label?: {
      meta?: LabelMeta;
    };
    icon?: {
      meta?: {
        icon?: string;
      };
    };
  }

  interface CardProductsSelector {
    id?: string;
    productItems?: ProductItem[];
  }

  const { productItems, id }: CardProductsSelector = $props();

  let headband: Headband | undefined = $state();
  $effect(() => {
    if (!ctx.bottomsheet?.open) {
      headband = undefined;
    }
  });

  let values = $state<Record<string, boolean>>({});
  let valid = $derived(
    Object.entries(values).filter(([_, value]) => value).length > 0,
  );
  let value = $derived(
    Object.entries(values).map(([id, selected]) => ({
      id,
      value: { selected },
    })),
  );

  $effect.pre(() => {
    if (!productItems) return;
    for (const item of productItems) {
      untrack(() => {
        if (!item.id) return;
        values[item.id] = Boolean(item.isSelected);
      });
    }
  });

  $effect(() => {
    if (!id) return;
    ctx.params[id] = {
      valid,
      value,
    };
  });

  function onClickCard<T extends HTMLElement = HTMLElement>(
    id?: string,
  ): MouseEventHandler<T> {
    return () => {
      if (!id) return;
      values[id] = !values[id];
    };
  }
</script>

{#snippet bottomSheetTitle()}
  {#if headband}
    <div class="flex flex-col space-y-1">
      <Label {...headband?.content?.title?.meta} />
      <Label {...headband?.content?.subtitle?.meta} />
    </div>
  {/if}
{/snippet}

{#snippet bottomSheetBody()}
  {#if headband}
    <div class="flex flex-col space-y-1">
      <LabelList {...headband?.content} />
    </div>
  {/if}
{/snippet}

{#snippet card(item: ProductItem)}
  {@const selected = item.id ? Boolean(values[item.id]) : false}
  {@const title = selected ? item.headerTitleSelected : item.headerTitle}
  {@const subtitle = selected
    ? item.headerSubtitleSelected
    : item.headerSubtitle}
  <button
    class="card"
    onclick={onClickCard(item.id)}
    type="button"
    class:selected
  >
    <div class="flex flex-col px-16px divide-y divide-#D3D5D5 w-full">
      <div class="flex space-x-2 justify-between w-full py-16px items-center">
        <div class="flex flex-col">
          <Label {...title?.meta} />
          <Label {...subtitle?.meta} />
        </div>
        <svg
          width="24"
          height="24"
          viewBox="0 0 24 24"
          fill="none"
          xmlns="http://www.w3.org/2000/svg"
        >
          <path
            fill-rule="evenodd"
            clip-rule="evenodd"
            d="M24 12C24 18.62 18.62 24 12 24C5.38 24 0 18.62 0 12C0 5.38 5.38 0 12 0C18.62 0 24 5.38 24 12ZM22 12C22 6.49 17.51 2 12 2C6.49 2 2 6.49 2 12C2 17.51 6.49 22 12 22C17.51 22 22 17.51 22 12ZM16.95 7.09998L18.36 8.50998L9.88001 17L5.64001 12.76L7.05001 11.34L9.88001 14.17L16.95 7.09998Z"
            style:fill={selected ? "#0F850F" : "#D3D5D5"}
          />
        </svg>
      </div>
      <div class="flex space-x-2 justify-between w-full py-16px items-center">
        <div class="flex space-x-4 items-center">
          {#if item.icon?.meta?.icon}
            <img
              src={item.icon?.meta?.icon}
              alt=""
              class="w-48px h-48px icon"
              style="object-fit: contain;"
            />
          {/if}
          <div class="flex flex-col">
            <Label {...item.bodyTitle?.meta} />
            <Label {...item.bodySubtitle?.meta} />
            <Label {...item.bodyDescription?.meta} />
          </div>
        </div>
      </div>
    </div>
    {#if selected && item.informativeHeadband}
      <!-- svelte-ignore a11y_no_static_element_interactions -->
      <!-- svelte-ignore a11y_click_events_have_key_events -->
      <div
        class="flex w-full space-x-2 bg-#00c1d4 p8px justify-center items-center"
        transition:slide={{ duration: 200, easing: expoOut }}
        onclick={(ev) => {
          ev.stopPropagation();
          ctx.bottomsheet = {
            open: true,
            snippets: {
              title: bottomSheetTitle,
              body: bottomSheetBody,
            },
          };
          headband = item.informativeHeadband;
          console.log(headband);
        }}
      >
        {#if item.informativeHeadband?.icon?.meta?.icon}
          <img
            src={item.informativeHeadband.icon?.meta?.icon}
            alt=""
            class="w-24px h-24px"
            style="object-fit: contain;"
          />
        {/if}
        <Label
          {...item.informativeHeadband?.label?.meta}
          class="w-auto"
          leadingNone
        />
      </div>
    {/if}
  </button>
{/snippet}

<div class="flex flex-col space-y-4">
  {#each productItems || [] as item}
    {@render card(item)}
  {/each}
</div>

<style>
  :not(.selected) .icon {
    filter: brightness(0%) invert(66%) sepia(22%) saturate(0%) hue-rotate(29deg)
      brightness(93%) contrast(92%);
  }
  .selected .icon {
    filter: brightness(0%) invert(57%) sepia(87%) saturate(1817%)
      hue-rotate(142deg) brightness(94%) contrast(106%);
  }
  button {
    outline: none;
  }
  .selected {
    --product-card-color: #00c1d4;
  }
  .card,
  .card * {
    transition-property: color, background-color, border-color,
      text-decoration-color, fill, stroke;
    transition-timing-function: cubic-bezier(0.4, 0, 0.2, 1);
    transition-duration: 200ms;
  }
  .card {
    overflow: hidden;
    display: flex;
    flex-direction: column;
    background-color: white;
    border-radius: 8px;
    border: 1px solid var(--product-card-color, transparent);
    @apply shadow-lg;
  }
</style>
