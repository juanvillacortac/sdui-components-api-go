<script lang="ts">
  import type { TextfieldMeta } from "./base/types";
  import TextField from "./base/TextField.svelte";
  import getWebviewContext from "../context.svelte";

  const ctx = getWebviewContext();

  let props: TextfieldMeta & {
    id?: string;
  } = $props();

  let value = $state(props.textField?.meta?.text || "");
  let isValid = $state(true);

  $effect(() => {
    [value];
    if (!props.id) {
      return;
    }
    ctx.params[props.id!] = {
      valid: isValid,
      value,
    };
  });
</script>

<TextField {...props} bind:value bind:isValid keyboardType="PHONE">
  {#snippet leftIcon()}
    <svg
      class="rounded-5px"
      viewBox="0 0 28 20"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
    >
      <path
        fill-rule="evenodd"
        clip-rule="evenodd"
        d="M0 0H28V20H0V0Z"
        fill="#FDFDFD"
      />
      <path
        fill-rule="evenodd"
        clip-rule="evenodd"
        d="M13.332 0H27.9987V20H13.332V0Z"
        fill="#00C1D4"
      />
      <path
        fill-rule="evenodd"
        clip-rule="evenodd"
        d="M0 0H9.33333V20H0V0Z"
        fill="#00C1D4"
      />
      <path
        fill-rule="evenodd"
        clip-rule="evenodd"
        d="M9.33984 0H18.6732V20H9.33984V0Z"
        fill="#FDFDFD"
      />
      <path
        d="M10.666 9.33073C10.666 10.5326 11.308 11.6235 12.3284 12.2155C12.6468 12.4003 13.0548 12.2919 13.2396 11.9735C13.4244 11.655 13.316 11.247 12.9975 11.0622C12.3842 10.7064 11.9993 10.0524 11.9993 9.33073C11.9993 8.96254 11.7009 8.66406 11.3327 8.66406C10.9645 8.66406 10.666 8.96254 10.666 9.33073ZM15.7934 12.1405C16.7444 11.5322 17.3327 10.4813 17.3327 9.33073C17.3327 8.96254 17.0342 8.66406 16.666 8.66406C16.2978 8.66406 15.9993 8.96254 15.9993 9.33073C15.9993 10.0217 15.6468 10.6515 15.075 11.0172C14.7648 11.2156 14.6742 11.6279 14.8726 11.9381C15.071 12.2482 15.4832 12.3389 15.7934 12.1405Z"
        fill="#27654B"
      />
      <path
        d="M13.9954 10.6647C14.7318 10.6647 15.3288 10.0678 15.3288 9.33138C15.3288 8.595 14.7318 7.99805 13.9954 7.99805C13.2591 7.99805 12.6621 8.595 12.6621 9.33138C12.6621 10.0678 13.2591 10.6647 13.9954 10.6647Z"
        fill="#FFB81C"
      />
    </svg>
  {/snippet}
</TextField>
