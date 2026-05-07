<script lang="ts">
    interface LottieAnimationProps {
        lottieAnimation?: {
            meta?: {
                animationURL?: string;
                loopMode?: true | false | boolean;
                animationSpeed?: number;
                width?: number;
                height?: number;
            }
        }
    }

    let {lottieAnimation}: LottieAnimationProps = $props();
</script>

{#if lottieAnimation?.meta?.animationURL}
    <div
    >
        <script src="https://unpkg.com/@dotlottie/player-component@latest/dist/dotlottie-player.mjs" type="module">
        </script>
        <dotlottie-player src={lottieAnimation?.meta?.animationURL}
                          background="transparent"
                          speed={lottieAnimation?.meta?.animationSpeed}
                          style:width={lottieAnimation?.meta.width ? `${lottieAnimation?.meta.width}px` : "100%"}
                          style:height={lottieAnimation?.meta.height ? `${lottieAnimation?.meta.height}px` : "auto"}
                          loop={lottieAnimation?.meta.loopMode || true}
                          autoplay>

        </dotlottie-player>
    </div>
{/if}