import type { BottomSheetMeta, ButtonRequest } from "./components/base/types";
import { getContext, setContext, type Snippet } from "svelte";

export type Params = Record<
  string,
  {
    valid: boolean;
    value: any;
  }
>;

export class WebviewContext {
  params: Params = $state({});
  pageData: PageData = $state({});
  stack: string[] = $state([]);
  onNavigate: ((page: string) => void) | undefined = $state();
  dataFetcher: DataFecther = $state(defaultDataFetcher);
  requestBuilder: RequestBuilder = $state(defaultRequestBuilder);
  responseTransformer: ResponseTransformer = $state(
    async (response) => response,
  );
  webviewData: WebviewData = $state({
    background_color: "#e5e5e5",
    accent_color: "#222222",
    loading: false,
  });
  rawMode: boolean = $state(false);
  webviewSize: { width: number; height: number } = $state({
    width: 0,
    height: 0,
  });
  bottomsheet: {
    open?: boolean;
    snippets?: {
      title?: Snippet;
      body?: Snippet<[{ maxHeight: number }]>;
    };
    content?: BottomSheetMeta;
  } = $state({
    open: false,
    snippets: {},
  });

  get deviceUUID(): string {
    let uuid = localStorage.getItem("uuid");
    if (!uuid) {
      uuid = crypto.randomUUID();
      localStorage.setItem("uuid", uuid);
    }
    return uuid;
  }

  get language(): string {
    let language = navigator.language.substring(0, 2);
    if (language != "es" && language != "en") {
      language = "en";
    }
    return language;
  }

  async goBack() {
    if (this.rawMode) {
      return;
    }
    if (this.stack.length <= 1) {
      return;
    }
    const last = this.stack[this.stack.length - 2];
    try {
      await this.navigate(last, {});
      this.stack.pop();
      this.stack.pop();
    } catch { }
    document.getElementById("webview");
  }

  async navigate(page: string, suppliedParams?: Params) {
    if (this.rawMode) {
      return;
    }
    if (!suppliedParams) {
      suppliedParams = { ...this.params };
    }
    this.webviewData.loading = true;
    const paramsMap: Record<string, any> = {};
    for (const key of Object.keys(suppliedParams)) {
      if (!suppliedParams[key].valid) {
        continue;
      }
      paramsMap[key] = suppliedParams[key].value;
    }

    let response: PageData = {};
    let url = `${import.meta.env.VITE_BASE_HOST}/api/flows/renderer/v1/render_page`;
    if (page) {
      url += `/${page}`;
    }
    console.log(url);
    try {
      response = await this.dataFetcher(url, {
        deviceUUID: this.deviceUUID,
        params: paramsMap,
        language: this.language,
        webviewContext: this,
      });
    } catch (err) {
      this.pageData.info = {
        type: "error",
        title: "¡Lo sentimos!",
        message: "Ha ocurrido un error inesperado, intente más tarde",
      };
      throw err;
    } finally {
      this.webviewData.loading = false;
    }

    if (response.page) {
      this.params = {};
      this.pageData = {
        page: response.page,
      };
      this.webviewData.pageKey = page;
      this.stack.push(page);
      if (this.webviewData.override_history_button) {
        window.history.pushState({}, "#");
      }
      this.rawMode = false;
    }
    if (response.info) {
      if (
        response.info.type != "error" &&
        response.page &&
        response.info.message
      ) {
        this.openInfoBottomsheet({
          title: response.info?.title,
          message: response.info?.message,
        });
      } else {
        this.pageData.info = {
          title: response.info?.title,
          message: response.info?.message,
          type: response.info?.type,
        };
      }
    }
    this.onNavigate?.(page);
  }

  async getRequestbyAction(
    action: string,
    path: string = "",
  ): Promise<ButtonRequest | undefined> {
    const methodPost = "POST";
    const requestBuilderContext = {
      deviceUUID: this.deviceUUID,
      language: this.language,
      params: [],
      webviewContext: this,
    };
    let requestContent;
    let buttonRequest = {
      path,
      request: { httpRequest: methodPost, body: {} },
    };
    // TODO: implement custom requests for download or share quotation
    switch (action) {
      case "download_quotation":
        buttonRequest.path = !path
          ? "/api/information/v2/crediConsumo/projection/pdf"
          : path;
        requestContent = { data: [{ name: 1 }] };
        break;
      case "share_quotation":
        buttonRequest.path = !path
          ? "/api/information/v1/crediConsumo/projection/email"
          : path;
        requestContent = {};
        break;
      default:
        return undefined;
    }
    buttonRequest.request.body = await this.requestBuilder(
      requestContent,
      requestBuilderContext,
    );
    return buttonRequest;
  }

  getURLFromPath(path: string): URL {
    const actualURL = new URL(
      this.webviewData.pageKey || "",
      window.location.href,
    );
    const base = `${actualURL.protocol}://${actualURL.host}`;
    return new URL(path, base);
  }

  async resolveAction(
    url: string,
    request: any,
    customActionResolver: (response: any) => Info,
  ) {
    this.webviewData.loading = true;
    let data;
    try {
      const res = await fetch(url, {
        method: request.httpRequest,
        body: JSON.stringify(request.body),
      });
      data = await res.json();
    } catch (err) {
      this.pageData.info = {
        type: "error",
        title: "¡Lo sentimos!",
        message: "Ha ocurrido un error inesperado, intente más tarde",
      };
      throw err;
    } finally {
      this.webviewData.loading = false;
    }
    this.pageData.info = customActionResolver(data);
  }

  openInfoBottomsheet({ title, message, type }: Info) {
    if (type) {
      this.pageData.info = {
        ...this.pageData.info,
        type,
      };
    }
    this.bottomsheet = {
      open: Boolean(title || message),
      content: {},
    };
    if (title) {
      this.bottomsheet.content!.title = {
        meta: {
          text: title,
          textColor: this.webviewData.accent_color,
          weightFont: "bold",
          textSize: 16,
          textAlignment: "left",
        },
      };
    }
    if (message) {
      this.bottomsheet.content!.content = [
        {
          description: {
            meta: {
              text: message,
              textColor: "#373939",
              weightFont: "regular",
              textSize: 16,
              textAlignment: "left",
            },
          },
        },
      ];
    }
  }
}

interface Info {
  type?: "success" | "error";
  title?: string;
  message?: string;
}

export interface WebviewData {
  override_history_button?: boolean;
  background_color?: string;
  accent_color?: string;
  loading?: boolean;
  pageKey?: string;
  organization?: string;
  flow?: string;
  project?: string;
  token?: string;
}

export interface PageData {
  info?: Info;
  page?: {
    title?: string;
    header?: any;
    body?: any[];
    footer?: any[];
  };
}

export interface DataFetcherContext {
  deviceUUID: string;
  language: string;
  params: Record<string, any>;
  webviewContext: WebviewContext;
}

export type DataFecther = (
  target: string,
  ctx: DataFetcherContext,
) => Promise<PageData>;

export type RequestBuilder = (
  requestContent: any,
  ctx: DataFetcherContext,
  meta?: any,
) => Promise<any>;

export type ResponseTransformer = (
  response: any,
  ctx: DataFetcherContext,
  meta?: any,
) => Promise<any>;

async function defaultRequestBuilder(
  requestContent: any,
  _ctx: DataFetcherContext,
): Promise<any> {
  return requestContent;
}

async function defaultDataFetcher(
  target: string,
  ctx: DataFetcherContext,
): Promise<PageData> {
  const paramsToSend = [];
  for (const key of Object.keys(ctx.params)) {
    paramsToSend.push({
      id: key,
      value: ctx.params[key],
    });
  }
  const body = await ctx.webviewContext.requestBuilder(
    {
      organizationId: ctx.webviewContext.webviewData.organization,
      flowKey: ctx.webviewContext.webviewData.flow,
      projectKey: ctx.webviewContext.webviewData.project,
      storeParams: paramsToSend,
    },
    ctx,
  );
  console.log("MAKING REQUEST: ", target, body);
  let headers: Record<string, string> = {
    "X-Sdui-Timezone": Intl.DateTimeFormat().resolvedOptions().timeZone,
    "X-Sdui-Platform": "web",
  };
  if (ctx.webviewContext.webviewData.token) {
    headers.Authorization = "Bearer " + ctx.webviewContext.webviewData.token;
  }
  const res = await fetch(target, {
    method: "POST",
    body: JSON.stringify(body),
    credentials: "include",
    mode: "cors",
    headers,
  });
  const data = await res.json();
  return {
    info: {
      type: data?.info?.type,
      title: data?.info?.title,
      message: data?.info?.message,
    },
    page: data?.responseContent?.data,
  };
}

const webviewContextKey = Symbol("webviewContext");

export default function getWebviewContext(
  key: any = webviewContextKey,
): WebviewContext {
  let ctx = getContext<WebviewContext | undefined>(key);
  if (!ctx) {
    ctx = setContext(key, new WebviewContext());
  }
  return ctx;
}
