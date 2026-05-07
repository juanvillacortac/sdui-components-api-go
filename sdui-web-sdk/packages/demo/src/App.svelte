<script lang="ts">
  // import "../../lib";
  import data from "./data.json";

  let pageKey: string | undefined = $state("test");
  let a = $state("hola");

  let b = $derived({ text: a });
  let c = `<p clascs="text-red-500 font-bold text-xl">{{= text }}</p>`;
</script>

<!-- <svelte:head> -->
<!--   <script -->
<!--     src="https://tribal-demo.tww.gt/cdn/sdui-web-sdk/sdui-web-sdk.umd.js?random=1923849839sadadasda" -->
<!--     type="module" -->
<!--   ></script> -->
<!-- </svelte:head> -->

<main class="flex h-screen w-full items-center flex-col">
  <!-- <input bind:value={a} /> -->
  <!-- <pre>{JSON.stringify(b)}</pre> -->
  <!-- {#if !endpoint} -->
  <!--   <tribal-dynamic-pages-webview -->
  <!--     use:initWebviewAction={{ -->
  <!--       onNavigate, -->
  <!--     }} -->
  <!--     class="flex w-full lg:max-w-25% h-full" -->
  <!--     data_info={JSON.stringify(data.info)} -->
  <!--     data_page={JSON.stringify(data.responseContent.data)} -->
  <!--   ></tribal-dynamic-pages-webview> -->
  <!-- {/if} -->

  <!-- <div class="flex w-72 mx-auto bg-red-500"> -->
  <!--   <div class="bg-gray-200 rounded-xl p4 hover:shadow-md cursor-move w-full"> -->
  <!--     <sdui-component-viewport> -->
  <!--       <script data-component type="application/json"> -->
  <!--       </script> -->
  <!--     </sdui-component-viewport> -->
  <!--   </div> -->
  <!-- </div> -->

  <!-- {#if pageKey} -->
  <!-- <sdui-page-viewport -->
  <!--   class="flex w-full lg:max-w-25% h-full" -->
  <!--   data_page={JSON.stringify(data.responseContent.data)} -->
  <!-- ></sdui-page-viewport> -->
  <sdui-page-viewport
    token=""
    class="flex w-full lg:max-w-25% h-full"
    organization="517fb005-d967-4c10-8762-57947df0103a"
    page="onboarding"
    flow="demo"
    project="expense_liquidation"
  ></sdui-page-viewport>
  <!-- {/if} -->
</main>

<style>
  /* :global(sdui-page-viewport) { */
  /*   @apply flex w-full sm:max-w-50% xl:max-w-25% h-full; */
  /* } */
  /* :global(sdui-component-viewport) { */
  /*   @apply flex w-full sm:max-w-50% xl:max-w-25%; */
  /* } */
</style>
