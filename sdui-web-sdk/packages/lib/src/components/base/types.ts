export interface LabelMeta {
  text?: string;
  linkTextBottomSheet?: BottomSheetMeta;
  secondaryText?: string | string[];
  linkText?: string | string[];
  secondaryTextColor?: string;
  secondaryWeightFont?: string;
  textAlignment?: "left" | "center" | "right" | string;
  textColor?: string;
  textSize?: number;
  weightFont?: "regular" | "normal" | "bold" | string;
  onclick?: () => void;
}

export interface TextfieldMeta {
  title?: { meta: LabelMeta };
  bottomSheet?: BottomSheetMeta;
  regex?: string;
  keyboardType?: string;
  minLength?: number;
  maxLength?: number;
  required?: boolean;
  errorLabel?: {
    meta?: LabelMeta;
  };
  textField?: {
    meta?: LabelMeta;
    placeHolder?: {
      meta?: LabelMeta;
    };
    prefixText?: {
      meta?: LabelMeta;
    };
  };
  singleValidation?: ValidationRule[];
  multipleValidation?: ValidationRule[];
}

export interface ValidationRule {
  id?: string;
  regexInline?: string;
  text?: string;
}

export interface RadioButtonOption {
  id?: string;
  isSelected?: boolean;
  label?: { meta: LabelMeta };
}

export interface BottomSheetMeta {
  title?: { meta?: LabelMeta };
  content?: {
    title?: { meta?: LabelMeta };
    description?: { meta?: LabelMeta };
  }[];
}

export interface CardMeta {
  errorSubtitle?: {
    meta?: LabelMeta;
  };
  errorTitle?: {
    meta?: LabelMeta;
  };
  subtitleCollapsed?: {
    meta?: LabelMeta;
  };
  subtitleExpandable?: {
    meta?: LabelMeta;
  };
  successSubtitle?: {
    meta?: LabelMeta;
  };
  successTitle?: {
    meta?: LabelMeta;
  };
  title?: {
    meta?: LabelMeta;
  };
  helpIcon?: {
    subtitleInfo?: {
      meta?: LabelMeta;
    };
  };
}

export interface IconMeta {
  icon?: string;
  foregroundColor?: string;
  gravity?: string;
}

export interface StatusChip {
  text: string;
  color: string;
  dotColor: string;
}

export interface IconButtonMeta {
  icon?: string;
  tintColor?: string;
  buttonRequest?: ButtonRequest;
  actionResolver?: (response: any) => any;
}

export interface ButtonRequest {
  path: string;
  request: {
    httpRequest: string;
    body: any;
  }
}

export interface FlowSelectorMeta {
  id: string;
  required: boolean;
  interactiveSelector: {
    hasSingleSelection: boolean;
    items: Array<ItemOptionMeta>;
  };
}
export interface ItemOptionMeta {
  id: string;
  icon: string;
  isSelected: boolean;
  isEnabled: boolean;
  label: { meta: LabelMeta };
  interactiveTextField?: TextfieldMeta;
}
