const componentsImports: Record<
  string,
  () => Promise<typeof import("*.svelte")>
> = {
  label: () => import("./components/Label.svelte"),
  checkbox: () => import("./components/Checkbox.svelte"),
  checkboxwithlink: () => import("./components/CheckboxWithLink.svelte"),
  button: () => import("./components/Button.svelte"),
  verticalspacer: () => import("./components/VerticalSpacer.svelte"),
  radiobuttonscard: () => import("./components/RadioButtonsCard.svelte"),
  radiobuttonscardv2: () => import("./components/RadioButtonsCardV2.svelte"),
  radiobuttongroup: () => import("./components/RadioButtonGroup.svelte"),
  imagecontainer: () => import("./components/ImageContainer.svelte"),
  interactivetextfield: () =>
    import("./components/InteractiveTextField.svelte"),
  phonenumbertextfield: () =>
    import("./components/PhoneNumberTextField.svelte"),
  currencytextfield: () => import("./components/CurrencyTextField.svelte"),
  interactivetextfieldscard: () =>
    import("./components/InteractiveTextFieldsCard.svelte"),
  interactiveOptionsCard: () =>
    import("./components/InteractiveOptionsCard.svelte"),
  interactiveDpiCard: () => import("./components/InteractiveDPICard.svelte"),
  interactiveSelfieCard: () =>
    import("./components/InteractiveSelfieCard.svelte"),
  listpicker: () => import("./components/ListPicker.svelte"),
  addressListpicker: () => import("./components/ListPicker.svelte"),
  cardProductsSelector: () =>
    import("./components/CardProductsSelector.svelte"),
  cardProductsTypeSelector: () =>
    import("./components/CardProductsSelector.svelte"),
  interactivedatetextfield: () =>
    import("./components/InteractiveDateTextField.svelte"),
  labelicon: () => import("./components/LabelIcon.svelte"),
  progressbar: () => import("./components/ProgressBar.svelte"),
  statuschip: () => import("./components/StatusChip.svelte"),
  summaryquotation: () => import("./components/SummaryQuotation.svelte"),
  lottieanimation: () => import("./components/LottieAnimation.svelte"),
  interactiveflowselector: () =>
    import("./components/InteractiveFlowSelector.svelte"),
  interactivetextfieldselector: () =>
    import("./components/InteractiveTextFieldSelector.svelte"),
  camerainput: () => import("./components/CameraInput.svelte"),
  custom: () => import("./components/CustomComponent.svelte"),
};

export default componentsImports;
