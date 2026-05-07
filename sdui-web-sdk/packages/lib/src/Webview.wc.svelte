<svelte:options
  customElement={{
    shadow: "open",
    tag: "sdui-page-viewport",
  }}
/>

<script lang="ts">
  import {
    default as getWebviewContext,
    type DataFecther,
    type RequestBuilder,
    type ResponseTransformer,
    type WebviewData,
  } from "./context.svelte";
  import Label from "./components/base/Label.svelte";
  import ComponentRenderer from "./ComponentRenderer.svelte";

  import Spinner from "./Spinner.svelte";
  import { expoOut } from "svelte/easing";
  import { fade } from "svelte/transition";
  import { untrack } from "svelte";
  import BottomSheet from "./components/base/BottomSheet.svelte";
  import Dialog from "./components/base/Dialog.svelte";

  const ctx = getWebviewContext();

  let {
    data_page,
    data_info,
    page,
    organization,
    project,
    flow,
    accent_color,
    __dataFetcher,
    __responseTransformer,
    __requestBuilder,
    ...props
  }: WebviewData & {
    __requestBuilder?: RequestBuilder;
    __responseTransformer?: ResponseTransformer;
    __dataFetcher?: DataFecther;
    data_page?: string;
    data_info?: string;
    data_voucher?: string;
  } = $props();

  $effect(() => {
    [
      page,
      organization,
      flow,
      project,
      data_page,
      data_info,
      accent_color,
      __requestBuilder,
      __dataFetcher,
      __responseTransformer,
    ];
    untrack(() => {
      updateWebview();
    });
  });

  function updateWebview() {
    // @ts-ignore
    $host().__ctx = ctx;
    if (__dataFetcher) {
      // @ts-ignore
      ctx.dataFetcher = __dataFetcher;
    }
    if (__responseTransformer) {
      // @ts-ignore
      ctx.responseTransformer = __responseTransformer;
    }
    if (__requestBuilder) {
      // @ts-ignore
      ctx.requestBuilder = __requestBuilder;
    }

    if (page) {
      ctx.webviewData.page = page;
    }
    if (flow) {
      ctx.webviewData.flow = flow;
    }
    if (project) {
      ctx.webviewData.project = project;
    }
    if (organization) {
      ctx.webviewData.organization = organization;
    }
    if (accent_color) {
      ctx.webviewData.accent_color = accent_color;
    }

    ctx.onNavigate = (page: string) => {
      $host().dispatchEvent(
        new CustomEvent("navigate", {
          detail: {
            page,
          },
        }),
      );
    };
    ctx.params = {};
    ctx.stack = [];
    ctx.webviewData = {
      ...ctx.webviewData,
      ...props,
    };
    const children = $host().children;
    for (var i = 0; i < children.length; i++) {
      const child = children[i];
      if (child.hasAttribute("data-info")) {
        try {
          ctx.pageData = {
            ...ctx.pageData,
            info: JSON.parse(child.innerHTML),
          };
          ctx.rawMode = true;
          ctx.openInfoBottomsheet({
            title: ctx.pageData.info?.title,
            message: ctx.pageData.info?.message,
          });
        } catch {}
      }
      if (child.hasAttribute("data-page")) {
        try {
          ctx.pageData = {
            ...ctx.pageData,
            page: JSON.parse(child.innerHTML),
          };
          ctx.rawMode = true;
        } catch {}
      }
    }
    if (!ctx.rawMode && page) {
      ctx.navigate(page);
    }
    if (props.override_history_button) {
      let onpopstate = window.onpopstate;
      window.onpopstate = function () {
        ctx.goBack();
      };
      return () => {
        window.onpopstate = onpopstate;
      };
    }
  }

  $effect(() => {
    if (!data_page) {
      return;
    }
    untrack(() => {
      try {
        ctx.pageData = { ...ctx.pageData, page: JSON.parse(data_page!) };
        ctx.rawMode = true;
      } catch {}
    });
  });

  $effect(() => {
    if (!data_info) {
      return;
    }
    untrack(() => {
      try {
        ctx.pageData = { ...ctx.pageData, info: JSON.parse(data_info!) };
        ctx.rawMode = true;
      } catch {}
    });
  });

  let body = $derived(
    (ctx.pageData?.page?.body || []).map((item) => ({
      ...item,
      ["$uuid"]: crypto.randomUUID(),
    })),
  );
  let footer = $derived(
    (ctx.pageData?.page?.footer || []).map((item) => ({
      ...item,
      ["$uuid"]: crypto.randomUUID(),
    })),
  );
</script>

<slot />

<div
  class="flex flex-col w-full h-full relative font-sans"
  bind:clientWidth={ctx.webviewSize.width}
  bind:clientHeight={ctx.webviewSize.height}
  style="background-color: {ctx.webviewData.background_color}"
>
  <div
    class="absolute w-full h-full flex-col flex inset-0 z20 pointer-events-none"
  >
    <BottomSheet />
  </div>
  <div
    class="absolute w-full h-full flex-col flex inset-0 z30 pointer-events-none"
  >
    <Dialog />
  </div>
  {#if ctx.webviewData.loading}
    <div
      transition:fade={{ duration: 400, easing: expoOut }}
      class="absolute w-full h-full flex inset-0 justify-center items-center z-20"
    >
      <div
        class="absolute w-full h-full opacity-80 flex"
        style="background-color: {ctx.webviewData.background_color}"
      ></div>
      <Spinner />
    </div>
  {/if}
  {#if ctx.pageData?.page?.title}
    <div
      class="p4 flex justify-between items-center shadow-lg relative"
      style="background-color: {ctx.webviewData.accent_color};"
    >
      {#if ctx.stack.length > 1}
        <button
          type="button"
          class="text-white flex text-xl w-24px h-24px"
          onclick={() => ctx.goBack()}
        >
          <svg
            xmlns="http://www.w3.org/2000/svg"
            viewBox="0 0 24 24"
            fill="none"
          >
            <path
              fill-rule="evenodd"
              clip-rule="evenodd"
              d="M15.7071 4.29289C16.0976 4.68342 16.0976 5.31658 15.7071 5.70711L9.41421 12L15.7071 18.2929C16.0976 18.6834 16.0976 19.3166 15.7071 19.7071C15.3166 20.0976 14.6834 20.0976 14.2929 19.7071L7.29289 12.7071C7.10536 12.5196 7 12.2652 7 12C7 11.7348 7.10536 11.4804 7.29289 11.2929L14.2929 4.29289C14.6834 3.90237 15.3166 3.90237 15.7071 4.29289Z"
              fill="currentColor"
            />
          </svg>
        </button>
      {/if}
      <div class="flex w-full items-center justify-center min-h-24px flex-col">
        <Label
          text={ctx.pageData?.page?.title}
          weightFont="bold"
          textColor="#fff"
          textAlignment="center"
        />
      </div>
      {#if ctx.stack.length > 1}
        <div class="min-w-24px flex"></div>
      {/if}
    </div>
  {/if}
  {#if ctx.pageData}
    <div class="w-full flex-col flex justify-between flex-grow h-0">
      <div class="flex flex-col w-full overflow-auto body-container flex-grow">
        {#each body as item (item.$uuid)}
          <ComponentRenderer props={item} />
        {/each}
      </div>
      <div class="flex flex-col w-full p-16px">
        {#each footer as item (item.$uuid)}
          <ComponentRenderer props={item} />
        {/each}
      </div>
    </div>
  {/if}
</div>

<style uno-preflights>
  @import "./reset.css";

  .body-container {
    -ms-overflow-style: none; /* Internet Explorer 10+ */
    scrollbar-width: none; /* Firefox */
    padding: 8px 16px 32px 16px;
  }
  .body-container::-webkit-scrollbar {
    display: none; /* Safari and Chrome */
  }
</style>
