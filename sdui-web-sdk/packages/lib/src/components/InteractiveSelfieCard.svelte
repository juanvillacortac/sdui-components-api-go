<script lang="ts">
  import Card from "./base/Card.svelte";
  import type { CardMeta, LabelMeta } from "./base/types";
  import getWebviewContext from "../context.svelte";
  import Label from "./base/Label.svelte";
  import Camera from "./base/Camera.svelte";
  import { untrack } from "svelte";

  const ctx = getWebviewContext();

  let capturePhoto: (() => string | null) | undefined = $state();

  let {
    id,
    expandableCard,
    required,
  }: {
    id?: string;
    expandableCard?: CardMeta & {
      description?: {
        meta?: LabelMeta;
      };
    };
    required?: boolean;
  } = $props();

  let image = $state("");

  function capture() {
    const photo = capturePhoto?.();
    if (photo) {
      image = photo;
      ctx.bottomsheet = {};
    }
  }

  function openCamera() {
    ctx.bottomsheet = {
      open: true,
      content: {
        title: {
          meta: {
            ...(expandableCard?.title?.meta || {}),
            textColor: ctx.webviewData.accent_color,
            textSize: 16,
            weightFont: "bold",
          },
        },
      },
      snippets: {
        body: cameraView,
      },
    };
  }

  $effect(() => {
    [image];
    if (!id) {
      return;
    }
    ctx.params[id] = {
      valid: Boolean(required && !!image),
      value: {
        bestImage: image.replace("data:image/png;base64,", ""),
      },
    };
  });
</script>

{#snippet cameraView()}
  <div class="flex flex-col w-full space-y-4 items-center">
    <div
      class="flex overflow-hidden rounded-full w-full h-full max-w-80% h-full bg-black"
      style="aspect-ratio: 1/1;"
    >
      <Camera bind:capturePhoto facingMode="user" mirror />
    </div>
    <button
      class="btn"
      onclick={capture}
      style:--button-bg-color={ctx.webviewData.accent_color}
    >
      <Label
        text="Tomar foto"
        textAlignment="center"
        textSize={14}
        weightFont="bold"
        element="span"
        textColor="white"
        leadingNone
      />
    </button>
    {#if expandableCard?.description?.meta}
      <Label {...expandableCard.description.meta} textAlignment="center" />
    {/if}
  </div>
{/snippet}

<Card
  {...expandableCard}
  iconUrl="data:image/svg+xml,%3Csvg%20width%3D%2236%22%20height%3D%2236%22%20viewBox%3D%220%200%2036%2036%22%20fill%3D%22none%22%20xmlns%3D%22http%3A%2F%2Fwww.w3.org%2F2000%2Fsvg%22%3E%0A%3Cpath%20d%3D%22M34.5%2025.5C33.675%2025.5%2033%2026.175%2033%2027V30C33%2031.65%2031.65%2033%2030%2033H27C26.175%2033%2025.5%2033.675%2025.5%2034.5C25.5%2035.325%2026.175%2036%2027%2036H30C33.315%2036%2036%2033.315%2036%2030V27C36%2026.175%2035.325%2025.5%2034.5%2025.5Z%22%20fill%3D%22%2300C1D4%22%2F%3E%0A%3Cpath%20d%3D%22M1.5%2010.5C2.325%2010.5%203%209.825%203%209V6C3%204.35%204.35%203%206%203H9C9.825%203%2010.5%202.325%2010.5%201.5C10.5%200.675%209.825%200%209%200H6C2.685%200%200%202.685%200%206V9C0%209.825%200.675%2010.5%201.5%2010.5Z%22%20fill%3D%22%2300C1D4%22%2F%3E%0A%3Cpath%20d%3D%22M9%2033H3V27C3%2026.175%202.325%2025.5%201.5%2025.5C0.675%2025.5%200%2026.175%200%2027V36H9C9.825%2036%2010.5%2035.325%2010.5%2034.5C10.5%2033.675%209.825%2033%209%2033Z%22%20fill%3D%22%2300C1D4%22%2F%3E%0A%3Cpath%20d%3D%22M27.0002%200C26.1752%200%2025.5002%200.675%2025.5002%201.5C25.5002%202.325%2026.1752%203%2027.0002%203H33.0002V9C33.0002%209.825%2033.6752%2010.5%2034.5002%2010.5C35.3252%2010.5%2036.0002%209.825%2036.0002%209V0H27.0002Z%22%20fill%3D%22%2300C1D4%22%2F%3E%0A%3Cpath%20d%3D%22M28.5%2016.5C28.5%2010.71%2023.79%206%2018%206C12.21%206%207.5%2010.71%207.5%2016.5V21C7.5%2026.79%2012.21%2031.5%2018%2031.5C23.79%2031.5%2028.5%2026.79%2028.5%2021V16.5ZM18%209C20.445%209%2022.59%2010.185%2023.955%2012H16.5C15.3%2012%2014.28%2011.295%2013.8%2010.29C15%209.48%2016.44%209%2018%209ZM25.5%2021C25.5%2025.14%2022.14%2028.5%2018%2028.5C13.86%2028.5%2010.5%2025.14%2010.5%2021V16.5C10.5%2015.03%2010.935%2013.68%2011.67%2012.525C12.765%2014.025%2014.52%2015%2016.5%2015H25.35C25.455%2015.48%2025.5%2015.99%2025.5%2016.5V21Z%22%20fill%3D%22%2300C1D4%22%2F%3E%0A%3Cpath%20d%3D%22M15%2018C14.175%2018%2013.5%2018.675%2013.5%2019.5V21C13.5%2021.825%2014.175%2022.5%2015%2022.5C15.825%2022.5%2016.5%2021.825%2016.5%2021V19.5C16.5%2018.675%2015.825%2018%2015%2018Z%22%20fill%3D%22%2300C1D4%22%2F%3E%0A%3Cpath%20d%3D%22M20.9998%2018C20.1748%2018%2019.4998%2018.675%2019.4998%2019.5V21C19.4998%2021.825%2020.1748%2022.5%2020.9998%2022.5C21.8248%2022.5%2022.4998%2021.825%2022.4998%2021V19.5C22.4998%2018.675%2021.8248%2018%2020.9998%2018Z%22%20fill%3D%22%2300C1D4%22%2F%3E%0A%3C%2Fsvg%3E%0A"
  isValid={!!image}
  expandable
>
  <div class="flex flex-col w-full space-y-4 items-center">
    <!-- svelte-ignore a11y_click_events_have_key_events -->
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div
      class="relative flex w-full w-full h-full max-w-128px max-h-128px"
      style="aspect-ratio: 1/1;"
    >
      {#if image}
        <div
          class="flex w-32px h-32px rounded-full absolute bottom-0 right-0 bg-#06AE49 border-white border-3px z-2 items-center justify-center"
        >
          <div
            class="w-24px h-24px flex i-material-symbols:check-rounded text-white"
          ></div>
        </div>
      {/if}
      <button
        class="flex overflow-hidden rounded-full w-full h-full items-center justify-center outline outline-2px"
        style:outline-color={image ? "#06AE49" : "transparent"}
        style:background-color={ctx.webviewData.accent_color}
        onclick={() => {
          openCamera();
        }}
      >
        {#if image}
          <img
            src={image}
            alt=""
            class="flex w-full h-full"
            style="object-fit: cover;"
          />
        {:else}
          <svg
            width="49"
            height="49"
            viewBox="0 0 49 49"
            fill="none"
            xmlns="http://www.w3.org/2000/svg"
          >
            <path
              d="M24.5002 17C19.5352 17 15.5002 21.035 15.5002 26C15.5002 30.965 19.5352 35 24.5002 35C29.4652 35 33.5002 30.965 33.5002 26C33.5002 21.035 29.4652 17 24.5002 17ZM24.5002 32C21.1852 32 18.5002 29.315 18.5002 26C18.5002 22.685 21.1852 20 24.5002 20C27.8152 20 30.5002 22.685 30.5002 26C30.5002 29.315 27.8152 32 24.5002 32Z"
              fill="#FDFDFD"
            />
            <path
              d="M39.5001 14V14.03C39.5001 14.03 39.3801 14 39.3201 14H34.2951L31.7451 10.175C31.4601 9.755 30.9951 9.5 30.5001 9.5H18.5001C18.0051 9.5 17.5251 9.755 17.2551 10.175L14.7051 14H9.51514C7.86514 14 6.51514 15.35 6.51514 17V36.5C6.51514 38.15 7.86514 39.5 9.51514 39.5H39.5151C41.1651 39.5 42.5151 38.15 42.5151 36.5V17C42.5151 15.35 41.1651 14 39.5151 14H39.5001ZM9.50014 36.5V17H15.5001C15.9951 17 16.4751 16.745 16.7451 16.325L19.2951 12.5H29.6901L32.2401 16.325C32.5251 16.745 32.9901 17 33.4851 17H39.3051C39.3051 17 39.4251 16.97 39.4851 16.97V36.5H9.50014Z"
              fill="#FDFDFD"
            />
          </svg>
        {/if}
      </button>
    </div>
    {#if image}
      <button
        class="btn"
        onclick={() => {
          openCamera();
        }}
        style:--button-bg-color={ctx.webviewData.accent_color}
      >
        <Label
          text="Repetir"
          textAlignment="center"
          textSize={14}
          weightFont="bold"
          element="span"
          textColor="white"
          leadingNone
        />
      </button>
    {/if}
    {#if expandableCard?.description?.meta && !image}
      <Label {...expandableCard.description.meta} textAlignment="center" />
    {/if}
  </div>
</Card>

<style>
  .btn {
    @apply flex py-16px px-32px shadow rounded-8px transform transition-200 hover:scale-98 disabled:scale-100 relative pointer-events-auto;
    will-change: transform;
    background-color: var(--button-bg-color);
  }
  button:disabled {
    background-color: var(--button-disabled-bg-color);
  }
</style>
