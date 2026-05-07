<script lang="ts">
  import type { IconButtonMeta, LabelMeta, IconMeta } from "./base/types";
  import StatusChip from "./base/StatusChip.svelte";
  import IconButton from "./base/IconButton.svelte";
  import Label from "./base/Label.svelte";
  import {
    shareQuotation,
    downloadQuotation,
  } from "./base/actionButtonResolvers";
  import getWebviewContext from "../context.svelte";
  import LabelIcon from "./base/LabelIcon.svelte";

  const ctx = getWebviewContext();

  interface CreditDetailsProps {
    idSummary: number;
    required: boolean;
    header: {
      status: {
        text: string;
        color: string;
        dotColor: string;
      };
      title: {
        meta: LabelMeta;
      };
      amount: {
        meta: LabelMeta;
      };
      options: {
        download: {
          icon: string;
          action: string;
          url?: string;
        };
        share: {
          icon: string;
          action: string;
          url?: string;
        };
      };
    };
    collection: Array<
      Array<{
        title: {
          meta: LabelMeta;
        };
        description: {
          meta: LabelMeta;
        };
      }>
    >;
    labelIconList?: Array<{
      labelIcon: {
        paddingLeft?: number;
        paddingRight?: number;
        label: { meta: LabelMeta };
        icon: { meta: IconMeta };
      };
    }>;
  }

  let props: CreditDetailsProps = $props();
  let shareIcon: IconButtonMeta | undefined = $state();
  let downloadIcon: IconButtonMeta | undefined = $state();
  const getIconActions = async () => {
    shareIcon = {
      icon: props.header.options.share.icon,
      buttonRequest: await ctx.getRequestbyAction(
        props.header.options.share.action,
        props.header.options.share.url,
      ),
      actionResolver: shareQuotation,
    };

    downloadIcon = {
      icon: props.header.options.download.icon,
      buttonRequest: await ctx.getRequestbyAction(
        props.header.options.download.action,
        props.header.options.download.url,
      ),
      actionResolver: downloadQuotation,
    };
  };
  getIconActions();
</script>

{#await getIconActions() then}
  <div class="bg-white rounded-lg shadow-md p-4 min-w-80 mx-auto">
    <div class="flex justify-between items-center mb-6">
      <StatusChip {...props.header.status} />
      <div class="flex space-x-2">
        <IconButton {...shareIcon} />
        <IconButton {...downloadIcon} />
      </div>
    </div>

    <Label {...props.header.title.meta} />
    <Label {...props.header.amount.meta} class="mb-6" />

    {#each props.collection as row, indexRow}
      <div
        class="grid grid-cols-2 gap-4 py-2 border-gray-300"
        class:border-t={indexRow < props.collection.length - 1}
        class:border-y={indexRow === props.collection.length - 1}
      >
        {#each row as item, index}
          <div class="border-gray-300" class:border-r={index < row.length - 1}>
            <Label {...item.title.meta} />
            <Label {...item.description.meta} />
          </div>
        {/each}
      </div>
    {/each}

    {#if props.labelIconList && props.labelIconList.length}
      <div class="mb-4"></div>
      {#each props.labelIconList as el}
        <LabelIcon
          {...{
            icon: el.labelIcon.icon.meta,
            label: el.labelIcon.label.meta,
            paddingLeft: el.labelIcon.paddingLeft,
            paddingRight: el.labelIcon.paddingRight,
          }}
        />
      {/each}
    {/if}
  </div>
{/await}
