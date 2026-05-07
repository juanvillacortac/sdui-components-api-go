<script lang="ts">
  import getWebviewContext from "../context.svelte";
  import Card from "./base/Card.svelte";
  import TextField from "./base/TextField.svelte";
  import type { LabelMeta, TextfieldMeta } from "./base/types";
  import { untrack, type ComponentProps } from "svelte";
  import Label from "./base/Label.svelte";
  import { search } from "../utils/search";
  import { slide } from "svelte/transition";
  import { expoOut } from "svelte/easing";

  const ctx = getWebviewContext();

  type Item<T = number> = {
    id: T;
    value: string;
  };

  let {
    id,
    title,
    leftIcon,
    subTitle,
    selectedText,
    listPicker,
    required,
    isVisible,
    contentFields,
  }: {
    id?: string;
    isVisible?: boolean;
    listPicker?: {
      url?: string;
      selectedValue?: Item;
      parentId?: string;
      items?: Item[];
      title?: {
        meta?: LabelMeta;
      };
      searchText?: {
        meta?: LabelMeta;
      };
    };
    title?: {
      meta?: LabelMeta;
    };
    selectedText?: {
      meta?: LabelMeta;
    };
    subTitle?: {
      meta?: LabelMeta;
    };
    leftIcon?: {
      icon?: {
        defaultIcon?: string;
      };
    };
    required?: boolean;
    contentFields?: {
      interactiveTextField?: TextfieldMeta & { id?: string; parentId?: string };
    }[];
  } = $props();

  let fetchedItems: Item[] | undefined = $state();

  async function fetchItems(url: string) {
    const body: any = {};
    if (listPicker?.parentId) {
      const item = ctx.params[listPicker.parentId].value as Item;
      body.data = {
        id: item.id,
      };
    }
    const finalUrl = new URL(
      url,
      ctx.webviewData.endpoint || window.location.toString(),
    );
    const fetcherCtx = {
      params: {},
      webviewContext: ctx,
      language: ctx.language,
      deviceUUID: ctx.deviceUUID,
    };
    const res = await fetch(finalUrl, {
      method: "POST",
      body: JSON.stringify(await ctx.requestBuilder(body, fetcherCtx)),
    });
    const data = await ctx.responseTransformer(await res.json(), fetcherCtx);
    return data.responseContent?.entitys as Item[];
  }

  let value: Item | undefined = $state();
  let fieldValues: Record<string, { valid: boolean; value: string }> = $state(
    {},
  );

  $effect.pre(() => {
    for (const field of contentFields || []) {
      if (
        !field.interactiveTextField?.id ||
        !field.interactiveTextField.parentId
      )
        continue;
      const value = field.interactiveTextField.textField?.meta?.text || "";
      fieldValues[field.interactiveTextField.id] = {
        valid: false,
        value: value,
      };
    }
  });

  const onclick: ComponentProps<typeof Card>["onclick"] = async () => {
    if (!enabled) return;
    searchStr = "";
    if (listPicker?.url) {
      if (listPicker.parentId || !fetchedItems) {
        ctx.webviewData.loading = true;
        try {
          fetchedItems = await fetchItems(listPicker?.url);
        } catch (err) {
          console.log(err);
        } finally {
          ctx.webviewData.loading = false;
        }
      }
    }
    ctx.bottomsheet = {
      open: true,
      snippets: {
        title: bottomSheetTitle,
        body: bottomSheet,
      },
    };
  };

  const onSelect: (item: Item) => ComponentProps<typeof Card>["onclick"] =
    (item) => () => {
      if (!enabled) return;
      searchStr = "";
      value = item;
      ctx.bottomsheet = {};
    };

  let enabled = $derived.by(() => {
    if (!listPicker?.parentId) return true;
    return Boolean(ctx.params[listPicker.parentId]?.value);
  });

  $effect.pre(() => {
    if ((listPicker?.parentId && listPicker?.url) || !enabled) {
      fetchedItems = undefined;
      if (listPicker?.parentId) {
        [ctx.params[listPicker.parentId].value];
      }
      value = undefined;
    }
  });

  $effect.pre(() => {
    if (!listPicker?.selectedValue) {
      return;
    }
    untrack(() => {
      value = listPicker.selectedValue;
    });
  });

  let searchStr = $state("");

  $effect(() => {
    if (!id) {
      return;
    }
    let valid = required ? Boolean(value) && required : true;
    let valueToSend: Item<any> | Item<any>[] | undefined;
    if (contentFields?.length) {
      valueToSend = [];
      if (value) {
        valueToSend.push(value);
      }
      for (const item of textFields) {
        if (!item.id || !item.parentId) continue;
        const target = fieldValues[item.id];
        if (!target) continue;
        if (!target.valid) {
          valid = false;
        }
        valueToSend.push({
          id: item.id,
          value: target.value,
        });
      }
    } else {
      if (value) {
        valueToSend = value;
      }
    }
    ctx.params[id] = {
      valid: valid,
      value: valueToSend,
    };
  });

  let items = $derived(fetchedItems || listPicker?.items || []);

  let filteredItems = $derived.by(() => {
    if (!searchStr?.trim()) return items || [];
    return search(items, searchStr, ["value"]);
  });

  let show = $derived.by(() => {
    if (isVisible === undefined) return true;
    if (!isVisible) {
      return listPicker?.parentId && enabled;
    }
    return true;
  });

  let textFields = $derived(
    contentFields
      ?.filter(
        (f) =>
          f.interactiveTextField?.parentId !== undefined &&
          value &&
          +f.interactiveTextField.parentId == value.id,
      )
      .map((f) => f.interactiveTextField || {}) || [],
  );
</script>

{#snippet bottomSheetTitle()}
  <div class="flex flex-col w-full space-y-4">
    {#if listPicker?.searchText}
      <TextField
        plain
        bind:value={searchStr}
        textField={{
          meta: {
            weightFont: "regular",
            textColor: ctx.webviewData.accent_color,
          },
          placeHolder: {
            meta: {
              ...listPicker.searchText?.meta,
              weightFont: "regular",
              textColor: "#8CA5BA",
            },
          },
        }}
      >
        {#snippet leftIcon()}
          <svg
            class="-my1"
            viewBox="0 0 28 28"
            fill="none"
            xmlns="http://www.w3.org/2000/svg"
          >
            <path
              d="M11.9583 3.5C7.30074 3.5 3.5 7.30074 3.5 11.9583C3.5 16.6159 7.30074 20.4167 11.9583 20.4167C13.8677 20.4167 15.6269 19.7709 17.0454 18.6963L22.5085 24.1582C22.616 24.2702 22.7447 24.3596 22.8872 24.4212C23.0297 24.4827 23.183 24.5153 23.3383 24.5169C23.4935 24.5184 23.6474 24.489 23.7911 24.4304C23.9349 24.3717 24.0654 24.2849 24.1752 24.1752C24.2849 24.0654 24.3717 23.9349 24.4304 23.7911C24.489 23.6474 24.5184 23.4935 24.5169 23.3383C24.5153 23.183 24.4827 23.0297 24.4212 22.8872C24.3596 22.7447 24.2702 22.616 24.1582 22.5085L18.6963 17.0454C19.7709 15.6269 20.4167 13.8677 20.4167 11.9583C20.4167 7.30074 16.6159 3.5 11.9583 3.5ZM11.9583 5.83333C15.3549 5.83333 18.0833 8.56177 18.0833 11.9583C18.0833 13.5892 17.4499 15.062 16.4199 16.1567C16.3197 16.2293 16.2316 16.3174 16.159 16.4176C15.0641 17.4489 13.5903 18.0833 11.9583 18.0833C8.56177 18.0833 5.83333 15.3549 5.83333 11.9583C5.83333 8.56177 8.56177 5.83333 11.9583 5.83333Z"
              fill="#003765"
            />
          </svg>
        {/snippet}
      </TextField>
    {/if}
  </div>
{/snippet}

{#snippet bottomSheet({ maxHeight }: { maxHeight: number })}
  <div
    class="flex flex-col w-full space-y-4 overflow-auto"
    style="max-height: {maxHeight}px;"
  >
    <div class="flex divide-y w-full flex-col -py4">
      {#each filteredItems || [] as item}
        {@const selected = value?.id == item.id}
        <!-- svelte-ignore a11y_click_events_have_key_events -->
        <!-- svelte-ignore a11y_no_static_element_interactions -->
        <div
          class="py4 px2 hover:bg-light-500 w-full flex items-center justify-between"
          class:bg-light-500={selected}
          onclick={onSelect(item)}
        >
          <Label
            text={item.value}
            textColor={ctx.webviewData.accent_color}
            textSize={14}
            textAlignment="left"
          />
          {#if selected}
            <svg
              class="min-w-18px"
              width="18"
              height="18"
              viewBox="0 0 18 18"
              fill="none"
              xmlns="http://www.w3.org/2000/svg"
            >
              <path
                fill-rule="evenodd"
                clip-rule="evenodd"
                d="M18 9C18 13.965 13.965 18 9 18C4.035 18 0 13.965 0 9C0 4.035 4.035 0 9 0C13.965 0 18 4.035 18 9ZM16.5 9C16.5 4.8675 13.1325 1.5 9 1.5C4.8675 1.5 1.5 4.8675 1.5 9C1.5 13.1325 4.8675 16.5 9 16.5C13.1325 16.5 16.5 13.1325 16.5 9ZM12.7125 5.32498L13.77 6.38248L7.41001 12.75L4.23001 9.56998L5.28751 8.50498L7.41001 10.6275L12.7125 5.32498Z"
                fill="#06AE49"
              />
            </svg>
          {/if}
        </div>
      {:else}
        <div class="py4 px2">
          <Label
            text="Sin registros"
            textColor={ctx.webviewData.accent_color}
            weightFont="bold"
            textSize={14}
            textAlignment="center"
          />
        </div>
      {/each}
    </div>
  </div>
{/snippet}

{#if show}
  <div
    class="flex flex-col space-y-16px"
    class:opacity-50={!enabled}
    class:cursor-not-allowed={!enabled}
  >
    <Card
      {title}
      {onclick}
      iconUrl={leftIcon?.icon?.defaultIcon}
      subtitleCollapsed={subTitle}
      successSubtitle={selectedText}
      successTitle={{
        meta: {
          ...title?.meta,
          text: value?.value || "",
        },
      }}
      isValid={Boolean(value)}
    >
      {#snippet rightIcon()}
        <svg
          class="w-full h-18px"
          viewBox="0 0 8 14"
          fill="none"
          xmlns="http://www.w3.org/2000/svg"
        >
          <path
            d="M5.58998 7.00005L0.287476 12.3026L1.34498 13.3676L7.71248 7.00005L1.34497 0.632553L0.287475 1.69755L5.58998 7.00005Z"
            fill="#00C1D4"
          />
        </svg>
      {/snippet}
    </Card>
    {#if textFields?.length}
      <div
        class="flex flex-col space-y-16px"
        transition:slide={{ duration: 200, easing: expoOut }}
        class:opacity-50={!enabled}
        class:cursor-not-allowed={!enabled}
      >
        {#each textFields as textField}
          {#if textField.id && textField.parentId}
            <TextField
              {...textField}
              bind:value={fieldValues[textField.id].value}
              bind:isValid={fieldValues[textField.id].valid}
            />
          {/if}
        {/each}
      </div>
    {/if}
  </div>
{/if}
