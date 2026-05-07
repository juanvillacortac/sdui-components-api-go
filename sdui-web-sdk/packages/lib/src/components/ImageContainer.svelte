<script lang="ts">
  interface ImageContainerProps {
    image?: {
      meta?: {
        alignment?: "left" | "center" | "right" | string;
        width?: number;
        height?: number;
        scaleType?: string;
        icon?: string;
      };
    };
    class?: string;
  }

  function getScale(scale: string): string {
    // switch (scale) {
    //   case "fill":
    //     return "cover";
    //   case "crop":
    //     return "fill";
    // }
    return "contain";
  }

  let { image, class: classNames }: ImageContainerProps = $props();
</script>

{#if image?.meta?.icon}
  <div
    class="flex w-full {image?.meta?.alignment == 'left'
      ? 'justify-start'
      : image?.meta?.alignment == 'right'
        ? 'justify-end'
        : 'justify-center'} {classNames}"
  >
    <img
      src={image?.meta?.icon}
      alt=""
      style:object-fit={getScale(image?.meta?.scaleType || "")}
      style:width={image?.meta.width ? `${image?.meta.width}px` : "100%"}
      style:height={image?.meta.height ? `${image?.meta.height}px` : "auto"}
    />
  </div>
{/if}
