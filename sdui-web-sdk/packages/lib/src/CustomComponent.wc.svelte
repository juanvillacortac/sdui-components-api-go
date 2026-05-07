<svelte:options
  customElement={{
    shadow: "open",
    tag: "sdui-custom-component-viewport",
  }}
/>

<script lang="ts">
  import { onMount } from "svelte";
  import CustomComponent from "./customComponents/CustomComponent.svelte";

  let {
    data,
  }: {
    data?: string;
  } = $props();

  let html = $state("");
  let css = $state("");
  let meta = $state({});

  onMount(async () => {
    const children = $host()?.children;
    for (var i = 0; i < children?.length; i++) {
      const child = children[i];
      if (child.hasAttribute("data-component")) {
        try {
          const parsed = JSON.parse(child.innerHTML || "{}");
          html = parsed?.html || "";
          css = parsed?.css || "";
          meta = parsed?.meta;
        } catch {}
      }
    }
  });

  $effect(() => {
    async function mutate() {
      if (!data) {
        return;
      }
      try {
        if (data) {
          const parsed = JSON.parse(data);
          html = parsed?.html || "";
          css = parsed?.css || "";
          meta = parsed?.meta;
        }
      } catch {}
    }
    mutate();
  });
</script>

<div class="flex flex-col w-full relative font-sans">
  <CustomComponent
    template={{ html, css, windi: true, fields: JSON.stringify(meta) }}
    fitParent
  />
</div>

<style uno-preflights>
  @import "./reset.css";
</style>
