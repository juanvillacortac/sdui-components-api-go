<script lang="ts">
  import Label from "./Label.svelte";
  import { fade, fly } from "svelte/transition";
  import getWebviewContext from "../../context.svelte";

  let ctx = getWebviewContext();

  let title = $derived(ctx.pageData?.info?.title);
  let message = $derived(ctx.pageData?.info?.message);
</script>

{#if ctx.pageData?.info?.type == "error"}
  <div class="h-full w-full flex flex-col pointer-events-auto">
    <div
      class="absolute bg-dark-500 bg-opacity-50 flex w-full h-full inset-0 pointer-events-auto z20 cursor-pointer"
      role="none"
      transition:fade={{ duration: 200 }}
      onclick={() => {
        ctx.pageData!.info = undefined;
      }}
    ></div>
    <div
      class="absolute w-full h-full flex p8 flex-col z20 justify-center items-center pointer-events-none overflow-hidden"
    >
      <div
        class="flex flex-col w-full items-center"
        transition:fly={{ y: "0.5rem", duration: 200 }}
      >
        <div
          class="rounded bg-white flex flex-col w-full p4 shadow-xl pointer-events-auto space-y-2"
        >
          {#if title}
            <div class="flex items-center w-full justify-between">
              <Label
                text={title}
                textSize={16}
                textColor={ctx.webviewData.accent_color}
                weightFont="bold"
                textAlignment="left"
              />
            </div>
          {/if}

          {#if message}
            <div class="flex items-center w-full justify-between">
              <Label
                text={message}
                textSize={16}
                textColor="#222222"
                textAlignment="left"
              />
            </div>
          {/if}
          <div class="flex w-full justify-end">
            <button
              class="text-gray-500 hover:text-gray-400 font-bold text-16px"
              type="button"
              onclick={() => {
                ctx.pageData!.info = undefined;
              }}>{ctx.language == "es" ? "Aceptar" : "Accept"}</button
            >
          </div>
        </div>
      </div>
    </div>
  </div>
{/if}
