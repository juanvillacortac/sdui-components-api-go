<script lang="ts">
  import type { LabelMeta } from "./types";
  import getWebviewContext from "../../context.svelte";

  const ctx = getWebviewContext();

  let {
    text,
    linkText,
    linkTextBottomSheet,
    secondaryText,
    secondaryTextColor,
    secondaryWeightFont,
    weightFont = "normal",
    textAlignment = "center",
    textColor = "#000000",
    textSize = 16,
    onclick,
    element = "p",
    class: className,
    leadingNone,
    paddingLeft = 0,
    paddingRight = 0,
  }: LabelMeta & {
    paddingLeft?: number;
    paddingRight?: number;
    leadingNone?: boolean;
    element?: string;
    class?: string;
  } = $props();

  interface TextSegment {
    isSecondary: boolean;
    isBottomSheetLink: boolean;
    text: string;
  }

  function splitText(text: string, segments: string[]): TextSegment[][] {
    if (!text) {
      return [];
    }

    const lines = text.split("\n");

    if (!segments.length) {
      return lines.map((text) => [
        { isSecondary: false, isBottomSheetLink: false, text },
      ]);
    }

    let results: TextSegment[][] = [];

    for (const text of lines) {
      // Variable to track the starting point of the search in the original text
      let start = 0;

      let result: TextSegment[] = [];

      // Iterate over each provided segment
      segments
        .map((s) => ({
          isBottomSheetLink: s.startsWith("$bottomsheet:"),
          text: s.replace("$bottomsheet:", ""),
        }))
        .forEach((segment) => {
          // Find the position of the segment in the text
          let index = text.indexOf(segment.text, start);

          if (index > -1) {
            // If there is text between the last found segment and the current one, add it
            if (index > start) {
              result.push({
                isSecondary: false,
                isBottomSheetLink: false,
                text: text.slice(start, index),
              });
            }

            // Add the current segment to the result array
            result.push({
              isSecondary: true,
              isBottomSheetLink: segment.isBottomSheetLink,
              text: segment.text,
            });

            // Update the start to search for the next segment after the current one
            start = index + segment.text.length;
          }
        });

      // If there is remaining text after the last segment, add it to the result
      if (start < text.length) {
        result.push({
          isSecondary: false,
          isBottomSheetLink: false,
          text: text.slice(start),
        });
      }

      results.push(result);
    }

    return results;
  }

  let secondaryTextTarget = $derived.by(() => {
    let target: string[] = [];

    if (linkText) {
      if (typeof linkText === "string") {
        target.push(`$bottomsheet:${linkText}`);
      } else {
        target = target.concat(
          [...linkText].map((text) => `$bottomsheet:${text}`),
        );
      }
    }

    if (secondaryText) {
      if (typeof secondaryText === "string") {
        target.push(secondaryText as string);
      } else {
        target = target.concat([...secondaryText]);
      }
    }

    return target;
  });

  let lines = $derived(splitText(text || "", secondaryTextTarget));
</script>

{#each lines || [] as segments}
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <svelte:element
    this={element || "p"}
    {onclick}
    class:leading-none={leadingNone}
    class="w-full leading-tight {className} {textAlignment == 'left'
      ? 'text-left'
      : textAlignment == 'right'
        ? 'text-right'
        : 'text-center'}"
    style="
        font-weight: {weightFont};
        font-size: {textSize}px;
        color: {textColor || 'black'}"
  >
    {#if paddingLeft > 0}
      <span style="width: {paddingLeft}px;" class="inline-block"></span>
    {/if}
    {#each segments as segment}
      {#if segment.isSecondary}
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <span
          class:underline={segment.isBottomSheetLink}
          class:!text-[#1D9AFF]={segment.isBottomSheetLink}
          class:cursor-pointer={segment.isBottomSheetLink}
          onclick={() => {
            if (segment.isSecondary && linkTextBottomSheet) {
              ctx.bottomsheet = {
                open: true,
                content: linkTextBottomSheet,
              };
            }
          }}
          style="
        font-weight: {secondaryWeightFont || weightFont};
        color: {secondaryTextColor || textColor || 'black'}"
          >{segment.text}</span
        >
      {:else}
        <span>{segment.text}</span>
      {/if}
    {/each}
    {#if paddingRight > 0}
      <span style="width: {paddingRight}px;" class="inline-block"></span>
    {/if}
  </svelte:element>
{/each}
