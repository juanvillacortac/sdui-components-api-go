<script lang="ts">
  import type {
    ClipboardEventHandler,
    FormEventHandler,
    HTMLInputAttributes,
  } from "svelte/elements";
  import ComponentTitle from "./ComponentTitle.svelte";
  import type { TextfieldMeta } from "./types";
  import Label from "./Label.svelte";
  import { fade, slide } from "svelte/transition";
  import type { Snippet } from "svelte";
  import { expoOut } from "svelte/easing";
  import {
    parseDate,
    parseDateBrowser,
    isValidDate,
    validateAndFormatDate,
  } from "./helpers";

  let {
    title,
    bottomSheet,
    textField,
    regex,
    singleValidation,
    errorLabel,
    required,
    minLength,
    maxLength,
    value = $bindable(""),
    leftIcon,
    rightIcon,
    isValid = $bindable(Boolean(required && value)),
    keyboardType,
    multipleValidation,
    decimalInput,
    plain,
    minDate,
    maxDate,
    dateFormat,
  }: TextfieldMeta & {
    value?: string;
    leftIcon?: Snippet;
    rightIcon?: Snippet;
    isValid?: boolean;
    decimalInput?: boolean;
    plain?: boolean;
    minDate?: number;
    maxDate?: number;
    dateFormat?: string;
  } = $props();

  let isFocused = $state(false);
  let leftIconsWidth = $state(0);
  let rightIconsWidth = $state(0);
  let isDateField = keyboardType?.toLowerCase() === "date";
  let inputType = isDateField ? "date" : "text";
  let minDateBrowser: string | undefined = $state();
  let maxDateBrowser: string | undefined = $state();
  let valueDate = $state("");
  const defaultDateFormat = "dd/MM/yyyy";

  if (isDateField) {
    valueDate = parseDateBrowser(value, dateFormat || defaultDateFormat);
    minDateBrowser = parseDateBrowser(
      minDate || 0,
      dateFormat || defaultDateFormat,
    );
    maxDateBrowser = parseDateBrowser(
      maxDate || 0,
      dateFormat || defaultDateFormat,
    );
  }

  let inputmode = $derived.by((): HTMLInputAttributes["inputmode"] => {
    switch ((keyboardType || "").toLowerCase()) {
      case "phone":
        return "tel";
      case "decimal":
        return "decimal";
      case "int":
        return "numeric";
      case "email":
        return "email";
    }
    return "text";
  });

  let singleValidationError = $derived.by(() => {
    if (!value || !singleValidation) {
      return null;
    }
    for (const rule of singleValidation || []) {
      if (!rule.id || !rule.regexInline) {
        continue;
      }
      const reg = new RegExp(rule.regexInline || "", "gm");
      switch (rule.id) {
        case "errorMinLength":
          if (value && value.length < (minLength || 0)) {
            return rule.text;
          }
        case "errorRegex":
          if (!value.match(reg)) {
            return rule.text || "";
          }
      }
    }
    return null;
  });

  let multipleValidationError = $derived.by(() => {
    return (multipleValidation || [])
      .filter((rule) => !!rule.regexInline)
      .map((rule) => {
        const reg = new RegExp(rule.regexInline || "", "gm");
        return { ...rule, valid: !!value.match(reg) };
      });
  });

  let isError = $derived.by(() => {
    if (!value) {
      return false;
    }
    if (value.length < (minLength || 0)) {
      return true;
    }

    if (isDateField) {
      const parsedDate = parseDate(
        parseDateBrowser(value, dateFormat || defaultDateFormat),
      );
      if (!parsedDate || !isValidDate(parsedDate)) return true;
      const timestamp = parsedDate.getTime();
      if (minDate && timestamp < minDate) return true;
      if (maxDate && timestamp > maxDate) return true;
    }

    if (multipleValidationError.length) {
      for (const rule of multipleValidationError) {
        if (!rule.valid) {
          return true;
        }
      }
    }
    if (singleValidation) {
      return singleValidationError != null;
    }
    return false;
  });

  $effect.pre(() => {
    if (required) {
      isValid = Boolean(value && !isError);
    } else {
      isValid = Boolean(!isError);
    }
  });

  const onInput: FormEventHandler<HTMLInputElement> = (ev) => {
    const reg = new RegExp(regex || "", "gm");
    if (decimalInput) {
      onNumericInput(ev);
    }
    let str = ev.currentTarget.value;
    if (maxLength) {
      str = str.substring(0, maxLength);
      ev.currentTarget.value = str;
    }
    if (isDateField) str = validateAndFormatDate(str, dateFormat);
    if (str && regex && !reg.test(str)) {
      if (!isDateField) ev.currentTarget.value = value;
    } else {
      value = str;
    }
  };

  // Función para formatear el número con comas para los miles
  function formatNumber(num: string) {
    if (num === "") return "";

    // Separar en parte entera y decimal
    let [integerPart, decimalPart] = num.split(".");

    // Eliminar cualquier carácter no numérico en la parte entera
    integerPart = integerPart.replace(/[^\d]/g, "");

    // Eliminar ceros a la izquierda en la parte entera
    if (integerPart.length > 1) {
      integerPart = integerPart.replace(/^0+/, "");
    }

    // Formatear la parte entera con comas para los miles
    integerPart = integerPart.replace(/\B(?=(\d{3})+(?!\d))/g, ",");

    // Validar la parte decimal (eliminar caracteres no numéricos)
    if (decimalPart !== undefined) {
      decimalPart = decimalPart.replace(/[^\d]/g, ""); // Solo permitir números en la parte decimal
    }

    // Retornar el número formateado, con la parte decimal si existe
    return decimalPart !== undefined
      ? `${integerPart}.${decimalPart}`
      : integerPart;
  }

  const onNumericInput: FormEventHandler<HTMLInputElement> = (event) => {
    const inputElement = event.currentTarget!;
    let inputValue = inputElement.value;

    // Guardar la posición actual del cursor antes de formatear
    const cursorPosition = inputElement.selectionStart || 0;

    // Eliminar cualquier carácter no numérico o punto decimal extra
    inputValue = inputValue.replace(/[^0-9.]/g, "");

    // Validar que solo haya un punto decimal
    const decimalCount = (inputValue.match(/\./g) || []).length;
    if (decimalCount > 1) {
      // Si hay más de un punto decimal, eliminar el último punto agregado
      inputValue = inputValue.substring(0, inputValue.lastIndexOf("."));
    }

    // Eliminar las comas del valor actual para procesarlo sin formato
    let rawValue = inputValue.replace(/,/g, "");

    // Formatear el valor
    const formattedValue = formatNumber(rawValue);

    // Si el valor formateado es diferente, actualizar el valor y ajustar el cursor
    if (formattedValue !== value) {
      event.currentTarget.value = formattedValue;
      value = formattedValue;

      // Ajustar la posición del cursor
      const newCursorPosition =
        cursorPosition + (formattedValue.length - rawValue.length);
      requestAnimationFrame(() => {
        inputElement.setSelectionRange(newCursorPosition, newCursorPosition);
      });
    }
  };

  const onPaste: ClipboardEventHandler<HTMLInputElement> = (event) => {
    if (decimalInput) {
      event.preventDefault(); // Evita el comportamiento por defecto del pegado
      // @ts-ignore
      const clipboardData = event.clipboardData || window.clipboardData;
      const pastedData = clipboardData.getData("text");

      // Eliminar cualquier carácter no numérico y aplicar formato
      let sanitizedData = pastedData.replace(/[^0-9.]/g, "");

      // Validar que solo haya un punto decimal
      const decimalCount = (sanitizedData.match(/\./g) || []).length;
      if (decimalCount > 1) {
        // Si hay más de un punto decimal, eliminar el último punto agregado
        sanitizedData = sanitizedData.substring(
          0,
          sanitizedData.lastIndexOf("."),
        );
      }

      // Eliminar las comas del valor actual para procesarlo sin formato
      let rawValue = sanitizedData.replace(/,/g, "");

      // Formatear el valor
      const formattedValue = formatNumber(rawValue);

      // Actualizar el valor del input con el valor formateado
      value = formattedValue;

      // Ajustar la posición del cursor
      requestAnimationFrame(() => {
        const inputElement = event.currentTarget;
        inputElement.setSelectionRange(
          formattedValue.length,
          formattedValue.length,
        );
      });
    }
  };

  const onKeyUp: FormEventHandler<HTMLInputElement> = (event) => {
    if (!decimalInput) return;
    const inputElement = event.currentTarget;

    // Solo restablecemos la posición del cursor si no todo el texto está seleccionado
    if (inputElement.selectionStart === inputElement.selectionEnd) {
      inputElement.setSelectionRange(
        inputElement.selectionStart,
        inputElement.selectionEnd,
      );
    }
  };

  const onKeyDown: FormEventHandler<HTMLInputElement> = (event) => {
    if (isDateField) event.preventDefault();
  };

  const onClick: FormEventHandler<HTMLInputElement> = (event) => {
    if (isDateField) event.currentTarget.showPicker();
  };
</script>

{#snippet checkSvg()}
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
{/snippet}

{#snippet checkSvgDate()}
  <svg
    xmlns="http://www.w3.org/2000/svg"
    fill="none"
    viewBox="0 0 24 24"
    stroke-width="1.5"
    stroke="currentColor"
    class="size-6"
  >
    <path
      stroke-linecap="round"
      stroke-linejoin="round"
      d="M6.75 3v2.25M17.25 3v2.25M3 18.75V7.5a2.25 2.25 0 0 1 2.25-2.25h13.5A2.25 2.25 0 0 1 21 7.5v11.25m-18 0A2.25 2.25 0 0 0 5.25 21h13.5A2.25 2.25 0 0 0 21 18.75m-18 0v-7.5A2.25 2.25 0 0 1 5.25 9h13.5A2.25 2.25 0 0 1 21 11.25v7.5"
    />
  </svg>
{/snippet}

<div class="flex flex-col w-full space-y-2">
  {#if title}
    <ComponentTitle {title} {bottomSheet} />
  {/if}
  <div class="flex flex-col space-y-2">
    <div class="relative w-full flex">
      <div
        class="absolute flex h-full items-center pl-16px py-16px pointer-events-none space-x-2 leftIcons"
        bind:clientWidth={leftIconsWidth}
      >
        {#if leftIcon}
          <div class="h-18px flex w-auto">
            {@render leftIcon()}
          </div>
        {/if}
        {#if textField?.prefixText?.meta}
          <Label
            class="!w-auto"
            {...textField?.prefixText?.meta}
            textAlignment="left"
            leadingNone
          />
        {/if}
      </div>
      <div
        class="absolute flex h-full items-center pr-16px py-16px pointer-events-none space-x-2 rightIcons top-0 right-0"
        bind:clientWidth={rightIconsWidth}
      >
        {#if rightIcon}
          <div class="flex w-auto">
            {@render rightIcon()}
          </div>
        {/if}
        {#if isValid && value && !plain}
          <div
            transition:fade={{ duration: 100 }}
            class="flex h-full items-center pointer-events-none"
          >
            {@render checkSvg()}
          </div>
        {/if}
        {#if isDateField && (!isValid || !value || plain)}
          <div
            transition:fade={{ duration: 100 }}
            class="flex h-full items-center pointer-events-none"
          >
            {@render checkSvgDate()}
          </div>
        {/if}
      </div>
      <input
        onfocus={() => {
          isFocused = true;
        }}
        onblur={() => {
          isFocused = false;
        }}
        type={inputType}
        value={isDateField ? valueDate : value}
        min={minDateBrowser}
        max={maxDateBrowser}
        {inputmode}
        oninput={onInput}
        onpaste={onPaste}
        onkeyup={onKeyUp}
        onkeydown={onKeyDown}
        onclick={onClick}
        class="flex p-16px rounded-8px bg-white w-full border-2px border-transparent shadow-md leading-none"
        class:border-#00c1d4={isValid && value}
        class:error={isError}
        placeholder={textField?.placeHolder?.meta?.text}
        style:color={textField?.meta?.textColor}
        style:font-weight={textField?.meta?.weightFont}
        style:font-size="{textField?.meta?.textSize || 16}px"
        style:--ph-color={textField?.placeHolder?.meta?.textColor}
        style:--ph-font-weight={textField?.placeHolder?.meta?.weightFont}
        style:--ph-font-size="{textField?.placeHolder?.meta?.textSize || 16}px"
        style:padding-left="{Math.max(16, 8 + leftIconsWidth)}px"
        style:padding-right="{Math.max(16, 8 + rightIconsWidth)}px"
      />
    </div>
  </div>
  {#if errorLabel?.meta && singleValidationError && !isFocused}
    <div class="flex" transition:slide={{ duration: 200 }}>
      <Label
        {...errorLabel?.meta}
        text={singleValidationError}
        textAlignment="left"
      />
    </div>
  {/if}
  {#if multipleValidationError.length && value}
    <div
      class="flex flex-col space-y-8px items-start"
      transition:slide={{ duration: 200, easing: expoOut }}
    >
      {#each multipleValidationError as rule}
        <div
          class="flex items-center justify-start space-x-4px py4px px8px rounded-full"
          style:background-color={rule.valid
            ? "rgba(6, 174, 73, 0.15)"
            : "rgba(241, 56, 82, 0.13)"}
          style:color={rule.valid ? "#27654B" : "#B30022"}
        >
          {#if rule.valid}
            <svg
              width="14"
              height="14"
              viewBox="0 0 14 14"
              fill="none"
              xmlns="http://www.w3.org/2000/svg"
            >
              <path
                d="M7 0C3.13833 0 0 3.13833 0 7C0 10.8617 3.13833 14 7 14C10.8617 14 14 10.8617 14 7C14 3.13833 10.8617 0 7 0ZM5.76333 9.91667L3.29 7.44333L4.1125 6.62083L5.76333 8.27167L9.8875 4.1475L10.71 4.97L5.7575 9.9225L5.76333 9.91667Z"
                fill="#27654B"
              />
            </svg>
          {:else}
            <svg
              width="14"
              height="14"
              viewBox="0 0 14 14"
              fill="none"
              xmlns="http://www.w3.org/2000/svg"
            >
              <path
                d="M7 0C3.13833 0 0 3.13833 0 7C0 10.8617 3.13833 14 7 14C10.8617 14 14 10.8617 14 7C14 3.13833 10.8617 0 7 0ZM9.8875 9.065L9.065 9.8875L7 7.8225L4.935 9.8875L4.1125 9.065L6.1775 7L4.1125 4.935L4.935 4.1125L7 6.1775L9.065 4.1125L9.8875 4.935L7.8225 7L9.8875 9.065Z"
                fill="#B30022"
              />
            </svg>
          {/if}
          <span
            class="align-left leading-none"
            style="font-size: 11px; font-weight: 400;"
          >
            {rule.text}
          </span>
        </div>
      {/each}
    </div>
  {/if}
</div>

<style>
  input {
    transition: border-color;
    transition-duration: 100ms;
    line-height: 1;
  }

  input:focus,
  input:focus {
    outline: none;
  }

  input::-webkit-input-placeholder {
    color: var(--ph-color);
    font-size: var(--ph-font-size);
    font-weight: var(--ph-font-weight);
    line-height: 1;
  }

  input[type="date"]::-webkit-inner-spin-button,
  input[type="date"]::-webkit-calendar-picker-indicator {
    display: none;
    -webkit-appearance: none;
  }

  .leftIcons:not(:has(*)),
  .rightIcons:not(:has(*)) {
    display: none;
  }

  .error {
    border-color: #f13852;
  }
</style>
