<script lang="ts">
  import Label from "./Label.svelte";
  import { fade, fly } from "svelte/transition";
  import getWebviewContext from "../../context.svelte";

  const ctx = getWebviewContext();

  let title = $derived(ctx.bottomsheet?.content?.title);
  let content = $derived(ctx.bottomsheet?.content?.content);
</script>

{#if ctx.bottomsheet?.open}
  <div class="h-full w-full flex flex-col pointer-events-auto">
    <div
      class="absolute bg-dark-500 bg-opacity-50 flex w-full h-full inset-0 pointer-events-auto z20 cursor-pointer"
      role="none"
      transition:fade={{ duration: 200 }}
      onclick={() => {
        ctx.bottomsheet = { open: false };
      }}
    ></div>
    <div
      class="absolute w-full h-full flex px2 flex-col z20 justify-end pointer-events-none overflow-hidden"
    >
      <div
        class="flex flex-col w-full items-center"
        transition:fly={{ y: "50%", duration: 200 }}
      >
        <div
          class="rounded-full flex w-32 min-h-2 bg-gray-100 opacity-50 mb-4"
        ></div>
        <div
          class="rounded-t-xl bg-white flex flex-col w-full p4 shadow-xl pointer-events-auto space-y-4"
        >
          {#if ctx.bottomsheet.snippets?.title}
            {@render ctx.bottomsheet.snippets.title()}
          {:else if title?.meta?.text}
            <div class="flex items-center w-full justify-between">
              <Label {...title?.meta || {}} textAlignment="left" />
            </div>
          {/if}

          {#if ctx.bottomsheet.snippets?.body}
            {@render ctx.bottomsheet.snippets.body({
              maxHeight: ctx.webviewSize.height * 0.65,
            })}
          {:else if content?.length}
            <div
              class="w-full flex-col flex"
              style:max-height="{ctx.webviewSize.height * 0.65}px"
            >
              <div
                class="flex flex-col w-full overflow-auto body-container space-y-2"
              >
                {#each content as item}
                  {#if item.title}
                    <Label {...item.title.meta} />
                  {/if}
                  {#if item.description}
                    <Label {...item.description.meta} />
                  {/if}
                {/each}
              </div>
            </div>
          {/if}
        </div>
      </div>
    </div>
  </div>
{/if}

<style>
  .body-container {
    -ms-overflow-style: none; /* Internet Explorer 10+ */
    scrollbar-width: none; /* Firefox */
  }
  .body-container::-webkit-scrollbar {
    display: none; /* Safari and Chrome */
  }
</style>
