<script lang="ts">
  import Label from "./components/base/Label.svelte";
  import componentsImports from "./componentsImports";
  import getWebviewContext from "./context.svelte";

  const ctx = getWebviewContext();

  let {
    showSkeleton,
    props,
  }: { showSkeleton?: boolean; props?: any } & Record<string, any> = $props();

  function getParameterCaseInsensitive(
    object: Record<string, any>,
    key: string,
  ): any {
    const asLowercase = key.toLowerCase();
    const index = Object.keys(object).find(
      (k) => k.toLowerCase() === asLowercase,
    );
    return index ? object[index] : undefined;
  }
</script>

{#snippet skeleton()}
  {#if showSkeleton}
    <div class="skeleton w-full min-h-16 my2 rounded-lg shadow-lg"></div>
  {/if}
{/snippet}

{#if props?.type}
  {@const component = getParameterCaseInsensitive(
    componentsImports,
    props.type,
  )}

  {#if component !== undefined}
    {#await component()}
      {@render skeleton()}
    {:then Component}
      <Component.default {...props} />
    {/await}
  {:else}
    <div
      class="flex border-2 border-dashed p4 rounded-lg flex-col"
      style="border-color: {ctx.webviewData.accent_color}"
    >
      <Label
        text="WIP"
        textAlignment="center"
        weightFont="bold"
        textColor={ctx.webviewData.accent_color}
      />
      <Label
        class="font-mono"
        text={props.type}
        textAlignment="center"
        weightFont="bold"
        textColor={ctx.webviewData.accent_color}
      />
    </div>
  {/if}
{:else}
  {@render skeleton()}
{/if}

<style>
  .skeleton {
    display: flex;
    position: relative;
    overflow: hidden;
    @apply bg-gray-500;
    @apply opacity-25;
  }

  @keyframes skeleton-loading {
    0% {
      transform: skewX(-10deg) translateX(-100%);
    }
    100% {
      transform: skewX(-10deg) translateX(200%);
    }
  }

  .skeleton::before {
    content: "";
    position: absolute;
    background: linear-gradient(
      90deg,
      transparent,
      rgba(255, 255, 255, 0.3),
      transparent
    );
    width: 70%;
    height: 100%;
    top: 0;
    left: 0;
    animation: skeleton-loading 1.2s infinite;
  }
</style>
