<script lang="ts">
  import type { Snippet } from "svelte";
  import Label from "./Label.svelte";
  import type { CardMeta } from "./types";
  import { slide } from "svelte/transition";
  import { expoOut } from "svelte/easing";
  import getWebviewContext from "../../context.svelte";
  import type { MouseEventHandler } from "svelte/elements";

  const ctx = getWebviewContext();

  let {
    title: _title,
    subtitleCollapsed,
    subtitleExpandable,
    successTitle: _successTitle,
    successSubtitle,
    errorTitle,
    errorSubtitle,
    helpIcon,
    children,
    open = $bindable(false),
    onclick,
    iconUrl,
    isError,
    isValid,
    expandable,
    rightIcon,
  }: CardMeta & {
    expandable?: boolean;
    rightIcon?: Snippet;
    iconUrl?: string;
    children?: Snippet;
    open?: boolean;
    isError?: boolean;
    isValid?: boolean;
    onclick?: MouseEventHandler<HTMLDivElement>;
  } = $props();

  let outlineColor = $derived.by(() => {
    if (isError) return "#f13852";
    if (!open && !isValid) {
      return null;
    }
    return "#00c1d4";
  });

  let showHelp = $state(false);

  $effect(() => {
    if (!open) {
      showHelp = false;
    }
  });

  let title = $derived.by(() => {
    if (open) {
      return _title;
    }
    return isError ? errorTitle : isValid ? _successTitle : _title;
  });

  let subtitle = $derived.by(() => {
    if (open) {
      if (showHelp && helpIcon?.subtitleInfo) {
        return helpIcon?.subtitleInfo;
      }
      return subtitleExpandable;
    }
    return isError
      ? errorSubtitle
      : isValid
        ? successSubtitle
        : subtitleCollapsed;
  });
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<!-- svelte-ignore a11y_click_events_have_key_events -->
<div
  class="main border-2px rounded-8px bg-white shadow-md flex flex-col"
  onclick={(ev) => {
    if (ev.currentTarget) {
      if (expandable) {
        open = !open;
      }
      onclick?.(ev);
    }
  }}
  style:--expandable-outline-color={outlineColor}
>
  <div class="flex w-full justify-between space-x-4">
    <div class="flex space-x-16px" class:items-center={!expandable}>
      {#if iconUrl}
        <img
          src={iconUrl}
          class:isError
          class:isValid
          alt=""
          class="w-32px h-32px"
          style="object-fit: contain;"
        />
      {/if}
      <div class="flex flex-col">
        <Label {...title?.meta || {}} textAlignment="left" />
        <Label {...subtitle?.meta || {}} textAlignment="left" />
      </div>
    </div>
    {#if open}
      {#if helpIcon?.subtitleInfo}
        <div class="w-24px h-24px min-h-24px min-w-24px">
          <svg
            onclick={(ev) => {
              ev.stopImmediatePropagation();
              showHelp = !showHelp;
            }}
            viewBox="0 0 24 24"
            fill="none"
            xmlns="http://www.w3.org/2000/svg"
          >
            <path
              fill-rule="evenodd"
              clip-rule="evenodd"
              d="M12 21C7.035 21 3 16.965 3 12C3 7.035 7.035 3 12 3C16.965 3 21 7.035 21 12C21 16.965 16.965 21 12 21ZM12 4.5C7.8675 4.5 4.5 7.8675 4.5 12C4.5 16.1325 7.8675 19.5 12 19.5C16.1325 19.5 19.5 16.1325 19.5 12C19.5 7.8675 16.1325 4.5 12 4.5ZM12 6.74999C12.2325 6.74999 12.465 6.77249 12.6975 6.82499C13.8 7.07249 14.67 7.94999 14.9175 9.05249C15.105 9.86249 14.9625 10.68 14.5275 11.3625C14.1225 12 13.4775 12.465 12.75 12.6525V13.5C12.75 13.9125 12.4125 14.25 12 14.25C11.5875 14.25 11.25 13.9125 11.25 13.5V12.5025C11.25 11.88 11.685 11.3475 12.315 11.2125C12.705 11.13 13.05 10.89 13.2675 10.5525C13.485 10.2075 13.5525 9.79499 13.4625 9.38249C13.3425 8.84999 12.9 8.40749 12.3675 8.28749C12.24 8.25749 12.12 8.24249 12 8.24249C11.6625 8.24249 11.34 8.35499 11.07 8.57249C10.71 8.85749 10.5075 9.28499 10.5075 9.74249C10.5075 10.155 10.17 10.4925 9.75751 10.4925C9.34501 10.4925 9.00751 10.155 9.00751 9.74249C9.00751 8.82749 9.42001 7.97249 10.14 7.39499C10.68 6.96749 11.3325 6.74249 12.015 6.74249L12 6.74999ZM12.75 16.5C12.75 16.9142 12.4142 17.25 12 17.25C11.5858 17.25 11.25 16.9142 11.25 16.5C11.25 16.0858 11.5858 15.75 12 15.75C12.4142 15.75 12.75 16.0858 12.75 16.5Z"
              fill={ctx.webviewData.accent_color}
            />
          </svg>
        </div>
      {/if}
    {:else}
      <div class="flex flex-col justify-center items-center">
        <div class="w-18px h-18px min-h-18px min-w-18px">
          {#if isError}
            <svg
              width="18"
              height="18"
              viewBox="0 0 24 24"
              fill="none"
              xmlns="http://www.w3.org/2000/svg"
            >
              <path
                d="M14.655 8.28754L12 10.9425L9.34499 8.28754L8.28749 9.34504L10.9425 12L8.28749 14.655L9.34499 15.7125L12 13.0575L14.655 15.7125L15.7125 14.655L13.0575 12L15.7125 9.34504L14.655 8.28754Z"
                fill="#CB2533"
              />
              <path
                d="M12 21C16.965 21 21 16.965 21 12C21 7.035 16.965 3 12 3C7.035 3 3 7.035 3 12C3 16.965 7.035 21 12 21ZM12 4.5C16.1325 4.5 19.5 7.8675 19.5 12C19.5 16.1325 16.1325 19.5 12 19.5C7.8675 19.5 4.5 16.1325 4.5 12C4.5 7.8675 7.8675 4.5 12 4.5Z"
                fill="#CB2533"
              />
            </svg>
          {:else if isValid}
            <svg
              class="h-18px"
              width="18"
              height="18"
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
          {:else if expandable}
            <svg
              class="h-18px"
              width="14"
              height="8"
              viewBox="0 0 14 8"
              fill="none"
              xmlns="http://www.w3.org/2000/svg"
            >
              <path
                d="M7.00001 5.58998L1.69751 0.287476L0.632507 1.34498L7.00001 7.71248L13.3675 1.34498L12.3025 0.287476L7.00001 5.58998Z"
                fill="#00C1D4"
              />
            </svg>
          {:else if rightIcon}
            {@render rightIcon()}
          {/if}
        </div>
      </div>
    {/if}
  </div>
  {#if children && open && expandable}
    <div
      class="flex flex-col pt4"
      transition:slide={{ duration: 100, easing: expoOut }}
      style="will-change: height padding;"
      onclick={(ev) => {
        ev.stopImmediatePropagation();
      }}
    >
      {@render children()}
    </div>
  {/if}
</div>

<style>
  .main {
    padding: 14px;
    border-color: var(--expandable-outline-color, transparent);
  }
  img {
    filter: brightness(0%) invert(57%) sepia(87%) saturate(1817%)
      hue-rotate(142deg) brightness(94%) contrast(106%);
  }
  img.isError {
    filter: brightness(0%) invert(34%) sepia(49%) saturate(5551%)
      hue-rotate(334deg) brightness(99%) contrast(91%);
  }
  img.isValid {
    filter: brightness(0%) invert(34%) sepia(80%) saturate(1143%)
      hue-rotate(88deg) brightness(89%) contrast(90%) !important;
  }
</style>
