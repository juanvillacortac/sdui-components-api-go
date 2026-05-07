import "../lib";
import type { WebviewProps } from "../lib";
import type {
  DataFecther,
  DataFetcherContext,
  PageData,
} from "../lib/src/context.svelte";

let sessionId: string | undefined;

export async function requestBuilder(
  requestContent: any,
  _ctx: DataFetcherContext,
  _meta?: { auth?: boolean },
): Promise<any> {
  return requestContent;
}

export async function responseTransformer(
  response: any,
  _ctx: DataFetcherContext,
  _meta?: { auth?: boolean },
): Promise<any> {
  return response;
}

export const dataFetcher =
  ({ }: InitWebviewOptions): DataFecther =>
    async (target, ctx): Promise<PageData> => {
      const paramsToSend = [];

      for (const key of Object.keys(ctx.params)) {
        paramsToSend.push({
          id: key,
          value: ctx.params[key],
        });
      }

      const requestBuilderMeta = {
        auth: Boolean(sessionId),
      };

      const body = await ctx.webviewContext.requestBuilder(
        {
          storeParams: paramsToSend,
        },
        ctx,
        requestBuilderMeta,
      );

      const res = await fetch(target, {
        method: "POST",
        body: JSON.stringify(body),
      });

      const data = await ctx.webviewContext.responseTransformer(
        await res.json(),
        ctx,
        requestBuilderMeta,
      );

      return {
        info: {
          type: data?.info?.type,
          title: data?.info?.title,
          message: data?.info?.message,
        },
        page: data?.responseContent?.data,
      };
    };

const defaultWebviewOptions: WebviewProps = {};

export type Credentials = {
  token?: string;
};

export type InitWebviewOptions = WebviewProps &
  Credentials & {
    onNavigate?: (event: { key: string; title: string }) => void;
    endpointQuery?: string;
  };

const privateWebviewOptions: (keyof InitWebviewOptions)[] = ["onNavigate"];

export function initWebview(
  webview: HTMLElement | string,
  options: InitWebviewOptions = {},
): HTMLElement | undefined {
  let needsToAppend = false;
  let wrapper: Element | undefined | null;
  if (typeof webview == "string") {
    wrapper = document.querySelector(webview);
    if (!wrapper) {
      return;
    }
    if (wrapper.tagName.toLowerCase() == "sdui-page-viewport") {
      webview = wrapper as HTMLElement;
      if (webview.parentElement) {
        wrapper = webview.parentElement;
        webview.remove();
        needsToAppend = true;
      }
    } else {
      webview = document.createElement("sdui-page-viewport");
      needsToAppend = true;
    }
  } else {
    if (webview.tagName.toLowerCase() == "sdui-page-viewport") {
      if (webview.parentElement) {
        wrapper = webview.parentElement;
        webview.remove();
        needsToAppend = true;
      }
    }
  }

  // @ts-ignore
  webview.__requestBuilder = requestBuilder;
  //
  // @ts-ignore
  webview.__responseTransformer = responseTransformer;
  //
  // @ts-ignore
  webview.__dataFetcher = dataFetcher(options);

  for (const key in defaultWebviewOptions) {
    if (privateWebviewOptions.includes(key as any)) {
      continue;
    }
    // @ts-ignore
    if (webview[key] === undefined) {
      // @ts-ignore
      webview[key] = defaultWebviewOptions[key];
    }
  }
  for (const key in options) {
    if (privateWebviewOptions.includes(key as any)) {
      continue;
    }
    // @ts-ignore
    webview[key] = options[key];
  }

  webview.addEventListener("navigate", (e) => {
    // @ts-ignore
    const key = e.detail.page;
    const title =
      // @ts-ignore
      typeof webview.__ctx?.pageData?.page?.title === "string"
        ? // @ts-ignore
        webview.__ctx?.pageData?.page?.title
        : "";
    if (key) {
      options.onNavigate?.({
        key,
        title,
      });
    }
  });

  window.onpopstate = function() {
    // @ts-ignore
    if (webview.__ctx?.bottomsheet?.open) {
      // @ts-ignore
      webview.__ctx.bottomsheet = {};
      window.history.pushState({}, "");
    } else {
      // @ts-ignore
      webview.__ctx?.goBack();
    }
  };

  if (needsToAppend) {
    wrapper?.appendChild(webview);
  }

  return webview;
}

// @ts-ignore
window.initDynamicPagesWebview = initWebview;
