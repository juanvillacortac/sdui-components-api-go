<script lang="ts">
  import { onDestroy, onMount } from "svelte";
  import type { FormEventHandler } from "svelte/elements";

  let video: HTMLVideoElement | undefined = $state();
  let canvas: HTMLCanvasElement | undefined = $state();

  let stream: MediaStream | undefined = $state();

  let {
    capturePhoto = $bindable(),
    facingMode = "user",
    mirror,
  }: {
    capturePhoto?: () => string | null;
    facingMode?: "user" | "environment";
    mirror?: boolean;
  } = $props();

  onMount(async () => {
    capturePhoto = capturePhotoFn;
    try {
      stream = await navigator.mediaDevices.getUserMedia({
        video: { facingMode },
        audio: false,
      });
      video!.srcObject = stream;
      video!.play();
      show = true;
    } catch (err) {
      console.log(err);
    }
  });

  let streaming = $state(false);
  let show = $state(false);

  const width = 320;
  let height = $derived.by(() => {
    if (!video) return 0;
    let height = video.videoHeight / (video.videoWidth / width);
    if (isNaN(height)) {
      height = width / (4 / 3);
    }
    return height;
  });

  function capturePhotoFn(): string | null {
    if (!canvas || !video) return null;
    const context = canvas.getContext("2d");
    if (width && height && context) {
      canvas.width = width;
      canvas.height = height;
      context.drawImage(video, 0, 0, width, height);

      const data = canvas.toDataURL("image/png");
      return data;
    }
    return null;
  }

  const onCanPlay: FormEventHandler<HTMLVideoElement> = () => {
    if (!streaming && video && canvas) {
      video.setAttribute("width", width.toString());
      video.setAttribute("height", height.toString());
      canvas.setAttribute("width", width.toString());
      canvas.setAttribute("height", height.toString());
      streaming = true;
    }
  };

  onDestroy(() => {
    if (!stream) return;
    stream.getTracks().forEach((track) => {
      track.stop();
    });
  });
</script>

<!-- svelte-ignore a11y_media_has_caption -->
<div class="w-full h-full flex bg-black">
  <video
    bind:this={video}
    class="w-full h-full flex object-cover"
    class:opacity-0={!show}
    class:mirror
    oncanplay={onCanPlay}>Video stream not available.</video
  >
</div>

<canvas class="hidden" bind:this={canvas}></canvas>

<style>
  .mirror {
    -webkit-transform: scaleX(-1);
    transform: scaleX(-1);
  }

  video::-webkit-media-controls-overlay-play-button {
    display: none;
  }
  video::-webkit-media-controls-poster {
    background-color: black;
    background-image: none;
  }
</style>
