<script lang="ts">
  import CustomComponent from "../customComponents/CustomComponent.svelte";
  interface CustomComponentProps {
    meta?: any;
    data?: {
      html?: string;
      css?: string;
    };
  }
  let { data, meta }: CustomComponentProps = $props();
</script>

<div class="flex w-full">
  <CustomComponent
    fitParent
    template={{
      html: data?.html || "",
      css: data?.css || "",
      windi: true,
      fields: JSON.stringify(meta),
    }}
  />
</div>
