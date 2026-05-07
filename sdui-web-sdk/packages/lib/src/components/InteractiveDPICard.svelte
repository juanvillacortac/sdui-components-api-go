<script lang="ts">
  import { placeholders } from "./dpiPlaceholders";
  import { untrack } from "svelte";
  import Card from "./base/Card.svelte";
  import type { CardMeta, LabelMeta, TextfieldMeta } from "./base/types";
  import getWebviewContext from "../context.svelte";
  import Label from "./base/Label.svelte";
  import Camera from "./base/Camera.svelte";
  import TextField from "./base/TextField.svelte";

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
    if (!images || !dpiStep) return;
    const photo = capturePhoto?.();
    if (photo) {
      images[dpiStep] = photo;
      if (dpiStep == "back") {
        ctx.bottomsheet = {};
        dpiStep == undefined;
        dpiNumber = "";
      } else {
        dpiStep = "back";
      }
    }
  }

  function openCamera() {
    if (!images) {
      images = {
        front: null,
        back: null,
      };
    }
    dpiStep = "front";
    ctx.bottomsheet = {
      open: true,
      content: {
        title: {
          meta: {
            text: "Escanea tu DPI",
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

  type Side = "front" | "back";

  let dpiStep: Side | undefined = $state();

  let scanned = $derived.by(() => {
    return Boolean(images?.["front"] && images?.["back"]);
  });
  let dpiNumber = $state("");
  let images: Record<Side, string | null> | undefined = $state();

  let validText = $state(false);
  let valid = $derived.by(() => {
    if (!scanned) {
      return validText;
    }
    return scanned;
  });

  $effect(() => {
    if (!id) {
      return;
    }
    let value;
    if (scanned) {
      value = {
        frontImage: images?.front?.replace("data:image/png;base64,", ""),
        backImage: images?.back?.replace("data:image/png;base64,", ""),
      };
    } else {
      value = {
        dpiNumber,
      };
    }
    if (id == "verticalSpacer") {
      console.log(id, expandableCard);
    }
    ctx.params[id] = {
      valid,
      value,
    };
  });
</script>

{#snippet dpiImage(image: string)}
  <div
    class="flex w-full overflow-hidden h-full rounded-8px border border-2px relative border-#06AE49"
    style="aspect-ratio: 86/54;"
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
      class="flex flex-col space-y-4 border-2px border-dashed p16px rounded-8px w-full"
      style:border-color={ctx.webviewData.accent_color}
    >
      <div
        class="flex overflow-hidden rounded-8px w-full h-full h-full bg-black relative"
        style="aspect-ratio: 86/54;"
      >
        <img
          class="absolute w-full h-full opacity-50 z2"
          style:filter="grayscale(100%)"
          src={placeholders[dpiStep || "front"]}
          alt=""
        />
        <Camera bind:capturePhoto facingMode="user" />
      </div>
      <Label
        text={dpiStep == "front" ? "1/2 - Cara frontal" : "2/2 - Reverso"}
        textSize={12}
        textColor="#222222"
        leadingNone
      />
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
  iconUrl="data:image/svg+xml,%3Csvg width='36' height='36' viewBox='0 0 36 36' fill='none' xmlns='http://www.w3.org/2000/svg'%3E%3Cpath d='M9.64282 11.0703C7.16139 11.0703 5.14282 13.0889 5.14282 15.5703V16.856C5.14282 19.3375 7.16139 21.356 9.64282 21.356C12.1243 21.356 14.1428 19.3375 14.1428 16.856V15.5703C14.1428 13.0889 12.1243 11.0703 9.64282 11.0703ZM11.5714 16.856C11.5714 17.9232 10.71 18.7846 9.64282 18.7846C8.57568 18.7846 7.71425 17.9232 7.71425 16.856V15.5703C7.71425 14.5032 8.57568 13.6417 9.64282 13.6417C10.71 13.6417 11.5714 14.5032 11.5714 15.5703V16.856Z' fill='%230F850F'/%3E%3Cpath d='M5.14275 23.9289H7.71418H11.5713H14.1428C14.1428 22.5146 12.9856 21.3574 11.5713 21.3574H7.70131C6.28703 21.3574 5.12988 22.5146 5.12988 23.9289H5.14275Z' fill='%230F850F'/%3E%3Cpath d='M29.5715 21.3574H18.0001C17.2929 21.3574 16.7144 21.936 16.7144 22.6431C16.7144 23.3503 17.2929 23.9289 18.0001 23.9289H29.5715C30.2786 23.9289 30.8572 23.3503 30.8572 22.6431C30.8572 21.936 30.2786 21.3574 29.5715 21.3574Z' fill='%230F850F'/%3E%3Cpath d='M29.5715 16.2148H18.0001C17.2929 16.2148 16.7144 16.7934 16.7144 17.5006C16.7144 18.2077 17.2929 18.7863 18.0001 18.7863H29.5715C30.2786 18.7863 30.8572 18.2077 30.8572 17.5006C30.8572 16.7934 30.2786 16.2148 29.5715 16.2148Z' fill='%230F850F'/%3E%3Cpath d='M18.0001 13.6417H23.1429C23.8501 13.6417 24.4286 13.0632 24.4286 12.356C24.4286 11.6489 23.8501 11.0703 23.1429 11.0703H18.0001C17.2929 11.0703 16.7144 11.6489 16.7144 12.356C16.7144 13.0632 17.2929 13.6417 18.0001 13.6417Z' fill='%230F850F'/%3E%3Cpath d='M29.5714 11.0703H28.2857C27.5786 11.0703 27 11.6489 27 12.356C27 13.0632 27.5786 13.6417 28.2857 13.6417H29.5714C30.2786 13.6417 30.8571 13.0632 30.8571 12.356C30.8571 11.6489 30.2786 11.0703 29.5714 11.0703Z' fill='%230F850F'/%3E%3Cpath d='M5.14286 4.64258C2.30143 4.64258 0 6.94401 0 9.78544V30.3569H30.8571C33.6986 30.3569 36 28.0554 36 25.214V4.64258H5.14286ZM33.4286 25.214C33.4286 26.6283 32.2714 27.7854 30.8571 27.7854H2.57143V9.78544C2.57143 8.37115 3.72857 7.21401 5.14286 7.21401H33.4286V25.214Z' fill='%230F850F'/%3E%3C/svg%3E"
  isValid={valid}
  expandable
>
  <div class="flex flex-col w-full space-y-4 items-center">
    {#if !scanned}
      <TextField
        {...expandableCard?.interactiveTextField || {}}
        bind:value={dpiNumber}
        bind:isValid={validText}
        required
      >
        {#snippet rightIcon()}
          <button
            class="flex h-full w-full pointer-events-auto"
            onclick={openCamera}
          >
            <svg
              class="w-32px h-32px"
              viewBox="0 0 32 32"
              fill="none"
              xmlns="http://www.w3.org/2000/svg"
            >
              <path
                fill-rule="evenodd"
                clip-rule="evenodd"
                d="M10 17C10 13.69 12.69 11 16 11C19.31 11 22 13.69 22 17C22 20.31 19.31 23 16 23C12.69 23 10 20.31 10 17ZM12 17C12 19.21 13.79 21 16 21C18.21 21 20 19.21 20 17C20 14.79 18.21 13 16 13C13.79 13 12 14.79 12 17Z"
                fill="#003865"
              />
              <path
                fill-rule="evenodd"
                clip-rule="evenodd"
                d="M26 9.02V9H26.01C27.11 9 28.01 9.9 28.01 11V24C28.01 25.1 27.11 26 26.01 26H6.01001C4.91001 26 4.01001 25.1 4.01001 24V11C4.01001 9.9 4.91001 9 6.01001 9H9.47001L11.17 6.45C11.35 6.17 11.67 6 12 6H20C20.33 6 20.64 6.17 20.83 6.45L22.53 9H25.88C25.92 9 26 9.02 26 9.02ZM6.00001 11V24H25.99V10.98C25.95 10.98 25.87 11 25.87 11H21.99C21.66 11 21.35 10.83 21.16 10.55L19.46 8H12.53L10.83 10.55C10.65 10.83 10.33 11 10 11H6.00001Z"
                fill="#003865"
              />
            </svg>
          </button>
        {/snippet}
      </TextField>
    {:else}
      <div class="flex w-full space-x-4">
        {@render dpiImage(images?.["front"] || "")}
        {@render dpiImage(images?.["back"] || "")}
      </div>
      <div class="flex w-full space-x-4">
        <button
          class="btn-outline w-full"
          style:--button-bg-color={ctx.webviewData.accent_color}
          onclick={() => {
            images = undefined;
            dpiStep = undefined;
          }}
        >
          <Label
            text="Digitar"
            textAlignment="center"
            textSize={14}
            weightFont="bold"
            element="span"
            textColor={ctx.webviewData.accent_color}
            leadingNone
          />
        </button>
        <button
          class="btn w-full"
          onclick={openCamera}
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
      </div>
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
