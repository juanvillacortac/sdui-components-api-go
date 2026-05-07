<script lang="ts">
  import type { IconButtonMeta } from "./types";
  import getWebviewContext from "../../context.svelte";

  const ctx = getWebviewContext();

  let {
    icon,
    tintColor = "#003865",
    buttonRequest,
    actionResolver,
  }: IconButtonMeta = $props();
  let imageSize = 24;

  const handleAction = async () => {
    if (!buttonRequest || !actionResolver) return;
    const url = ctx.getURLFromPath(buttonRequest.path);
    if (!url) return;
    ctx.resolveAction(url.toString(), buttonRequest.request, actionResolver);
  };
</script>

<div role="button" tabindex="0" onclick={handleAction} onkeydown={handleAction}>
  <img
    src={icon}
    alt="ButtonIcon"
    class="object-cover"
    style="filter: drop-shadow(0 0 0 {tintColor}) brightness(0) saturate(100%); height: {imageSize}px; width: {imageSize}px;"
  />
</div>
