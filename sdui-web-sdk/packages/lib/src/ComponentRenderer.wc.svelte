<svelte:options
  customElement={{
    shadow: "open",
    tag: "sdui-component-viewport",
  }}
/>

<script lang="ts">
  import ComponentRenderer from "./ComponentRenderer.svelte";
  import getWebviewContext from "./context.svelte";
  import Label from "./components/base/Label.svelte";

  let {
    data,
    componentKey,
    preview,
    organizationId,
    token,
  }: {
    data?: string;
    componentKey?: string;
    preview?: boolean;
    token?: string;
    organizationId?: string;
  } = $props();
  let component: any | undefined = $state.raw();

  let ctx = getWebviewContext();
  let error = $state(false);

  async function fetchComponent(meta: any, componentKey: string) {
    const body = {
      organizationId,
      generalParams: {
        lang: ctx.language,
      },
      batch: [
        {
          id: "component",
          component: componentKey || "",
          meta: meta,
        },
      ],
    };
    let headers: Record<string, string> = {
      "X-Sdui-Timezone": Intl.DateTimeFormat().resolvedOptions().timeZone,
      "X-Sdui-Platform": "web",
    };
    if (token) {
      headers.Authorization = "Bearer " + token;
    }
    const res = await fetch(
      `${import.meta.env.VITE_COMPONENT_HOST}/api/components/executor`,
      {
        method: "POST",
        headers,
        credentials: "include",
        mode: "cors",
        body: JSON.stringify(body),
      },
    );
    if (!res.ok) {
      throw new Error(await res.text());
    }
    const resData = await res.json();
    if (resData?.responseContent?.batch?.length) {
      return resData.responseContent.batch[0]?.data;
    }
    return undefined;
  }

  let computedMeta = $derived.by(() => {
    if (preview && componentKey) {
      return { $placeholder: true };
    }
    if (!data) {
      const children = $host()?.children;
      for (var i = 0; i < children?.length; i++) {
        const child = children[i];
        if (child.hasAttribute("data-component")) {
          return JSON.parse(child.innerHTML || "{}");
        }
      }
    }
    return JSON.parse(data || "{}");
  });
  //
  // onMount(async () => {
  //   try {
  //     if (preview && componentKey) {
  //       component = await fetchComponent({ $placeholder: true }, componentKey);
  //       return;
  //     }
  //     const children = $host()?.children;
  //     for (var i = 0; i < children?.length; i++) {
  //       const child = children[i];
  //       if (child.hasAttribute("data-component")) {
  //         if (componentKey) {
  //           component = fetchComponent(
  //             JSON.parse(child.innerHTML || "{}"),
  //             componentKey,
  //           );
  //         } else {
  //           component = JSON.parse(child.innerHTML || "{}");
  //         }
  //         error = false;
  //       }
  //     }
  //   } catch {
  //     error = true;
  //   }
  // });

  $effect(() => {
    async function mutate() {
      try {
        if (componentKey) {
          const rendered = await fetchComponent(computedMeta, componentKey);
          component = rendered;
        } else {
          component = computedMeta;
        }
        error = false;
      } catch {
        error = true;
      }
    }
    mutate();
  });
</script>

<div class="flex flex-col w-full relative font-sans">
  {#if error}
    <div
      class="flex border-2 border-dashed p4 rounded-lg flex-col border-red-500 text-red-500"
    >
      <div
        class="flex w-12 h-12 i-material-symbols-light:error-outline text-red-500 mx-auto"
      ></div>
      <Label
        class="!text-red-500 !text-md !font-bold"
        text="Error rendering component"
        textAlignment="center"
      />
    </div>
  {:else}
    <ComponentRenderer props={component} showSkeleton />
  {/if}
</div>

<style uno-preflights>
  @import "./reset.css";
</style>
