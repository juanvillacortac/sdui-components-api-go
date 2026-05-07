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
    ctx.params[props.id] = {
      valid: isValid,
      value,
    };
  });
</script>

<TextField
  {...props}
  bind:value
  bind:isValid
  keyboardType="DECIMAL"
  decimalInput
  regex="^[-0-9,.]*$"
/>
