<script lang="ts">
  import Card from "./base/Card.svelte";
  import type { CardMeta, LabelMeta, TextfieldMeta } from "./base/types";
  import getWebviewContext from "../context.svelte";
  import Label from "./base/Label.svelte";
  import Camera from "./base/Camera.svelte";

  const ctx = getWebviewContext();

  let capturePhoto: (() => string | null) | undefined = $state();

  let {
    id,
    expandableCard,
  }: {
    id?: string;
    expandableCard?: CardMeta & {
      interactiveTextField?: TextfieldMeta;
      description?: {
        meta?: LabelMeta;
      };
    };
    required?: boolean;
  } = $props();

  function capture() {
    const photo = capturePhoto?.();
    if (photo) {
      image = photo;
      ctx.bottomsheet = {};
    }
  }

  function closeBottomsheet() {
    ctx.bottomsheet = {};
  }

  function openCamera() {
    if (!image) {
      image = null;
    }
    ctx.bottomsheet = {
      open: true,
      content: {
        title: {
          meta: {
            text: "Toma una fotografía o sube una imagen",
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

  let image: string | null | undefined = $state();
  let files: FileList | undefined = $state();

  $effect(() => {
    if (files && files?.length) {
      image = URL.createObjectURL(files[0]);
      files = undefined;
      closeBottomsheet();
    }
  });

  let valid = $derived.by(() => {
    return Boolean(image);
  });

  $effect(() => {
    if (!id) {
      return;
    }
    ctx.params[id] = {
      valid,
      value: image,
    };
  });
</script>

{#snippet imagePreview(image: string)}
  <div
    class="flex w-full max-w-128px max-h-128px overflow-hidden h-full rounded-8px border border-2px relative border-#06AE49"
    style="aspect-ratio: 1/1;"
  >
    <img
      src={image}
      alt=""
      class="w-full h-full flex absolute"
      style="object-fit: cover;"
    />
    <div
      class="relative flex w-full h-full justify-center items-center"
      style="background-color: rgba(6, 174, 73, 0.2);"
    >
      <div
        class="flex w-32px h-32px rounded-full bg-#06AE49 border-white border-3px z-2 items-center justify-center"
      >
        <div
          class="w-24px h-24px flex i-material-symbols:check-rounded text-white"
        ></div>
      </div>
    </div>
  </div>
{/snippet}

{#snippet cameraView()}
  <div class="flex flex-col w-full space-y-4 items-center">
    <div
      class="flex overflow-hidden rounded-lg w-full h-full max-w-80% h-full bg-black"
      style="aspect-ratio: 1/1;"
    >
      <Camera bind:capturePhoto facingMode="environment" />
    </div>
    <div class="flex space-x-4 items-center">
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
      <button
        class="btn relative"
        onclick={(ev) => {
          ev.currentTarget.querySelector("input")?.click();
        }}
        style:--button-bg-color={ctx.webviewData.accent_color}
      >
        <Label
          text="Subir imagen"
          textAlignment="center"
          textSize={14}
          weightFont="bold"
          element="span"
          textColor="white"
          leadingNone
        />
        <input
          type="file"
          bind:files
          class="absolute top-0 left-0 w-full h-full hidden"
          accept="image/*"
        />
      </button>
    </div>
    {#if expandableCard?.description?.meta}
      <Label {...expandableCard.description.meta} textAlignment="center" />
    {/if}
  </div>
{/snippet}

<Card
  {...expandableCard}
  iconUrl={"data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' width='1em' height='1em' viewBox='0 0 32 32'%3E%3C!-- Icon from Carbon by IBM - undefined --%3E%3Ccircle cx='22' cy='24' r='2' fill='currentColor'/%3E%3Cpath fill='none' d='M22 28a4 4 0 1 1 4-4a4.004 4.004 0 0 1-4 4m0-6a2 2 0 1 0 2 2a2.003 2.003 0 0 0-2-2'/%3E%3Cpath fill='currentColor' d='M29.777 23.479A8.64 8.64 0 0 0 22 18a8.64 8.64 0 0 0-7.777 5.479L14 24l.223.522A8.64 8.64 0 0 0 22 30a8.64 8.64 0 0 0 7.777-5.478L30 24ZM22 28a4 4 0 1 1 4-4a4.005 4.005 0 0 1-4 4'/%3E%3Cpath fill='currentColor' d='M12 28H8V4h8v6a2.006 2.006 0 0 0 2 2h6v4h2v-6a.91.91 0 0 0-.3-.7l-7-7A.9.9 0 0 0 18 2H8a2.006 2.006 0 0 0-2 2v24a2.006 2.006 0 0 0 2 2h4Zm6-23.6l5.6 5.6H18Z'/%3E%3C/svg%3E"}
  isValid={valid}
  expandable
>
  <div class="flex flex-col w-full space-y-4 items-center">
    {#if image}
      {@render imagePreview(image)}
      <button
        class="btn"
        onclick={() => {
          openCamera();
        }}
        style:--button-bg-color={ctx.webviewData.accent_color}
      >
        <Label
          text="Tomar otra foto"
          textAlignment="center"
          textSize={14}
          weightFont="bold"
          element="span"
          textColor="white"
          leadingNone
        />
      </button>
    {:else}
      <div
        class="relative flex w-full w-full h-full max-w-128px max-h-128px"
        style="aspect-ratio: 1/1;"
      >
        <button
          class="flex overflow-hidden rounded-full w-full h-full items-center justify-center outline outline-2px"
          style:outline-color={image ? "#06AE49" : "transparent"}
          style:background-color={ctx.webviewData.accent_color}
          onclick={() => {
            openCamera();
          }}
        >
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
        </button>
      </div>
      <button
        class="btn"
        onclick={() => {
          openCamera();
        }}
        style:--button-bg-color={ctx.webviewData.accent_color}
      >
        <Label
          text="Tomar o subir imagen"
          textAlignment="center"
          textSize={14}
          weightFont="bold"
          element="span"
          textColor="white"
          leadingNone
        />
      </button>
    {/if}
  </div>
</Card>

<style>
  .btn {
    @apply flex py-16px px-32px shadow rounded-8px transform transition-200 hover:scale-98 disabled:scale-100 relative pointer-events-auto;
    will-change: transform;
    background-color: var(--button-bg-color);
  }
  .btn-outline {
    @apply flex py-14px px-30px shadow rounded-8px transform transition-200 hover:scale-98 disabled:scale-100 relative pointer-events-auto border-2px;
    will-change: transform;
    border-color: var(--button-bg-color);
  }
  button:disabled {
    background-color: var(--button-disabled-bg-color);
  }
</style>
