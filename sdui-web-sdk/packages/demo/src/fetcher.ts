// import "../../../dist/encryption/encryption.umd";

export function adequateWebview(webview: HTMLElement) {
  webview.addEventListener("navigate", (e) => {
    // @ts-ignore
    const page: string = e.detail.page;
    if (page) {
      const url = new URL(window.location.toString());

      const params = new URLSearchParams(url.search);

      params.set("endpoint", page);

      url.search = params.toString();

      window.history.pushState({}, "", url);

      // @ts-ignore
      if (typeof webview.__ctx?.pageData?.page?.title === "string") {
        // @ts-ignore
        document.title = webview.__ctx?.pageData?.page?.title;
      }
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

  // @ts-ignore
  // webview.__requestBuilder = async (requestContent, ctx, meta) => {
  //   const body = {
  //     info: {
  //       appLanguage: ctx.language,
  //       appVersion: "10.0.0",
  //       deviceType: "browser",
  //       deviceUUID: ctx.deviceUUID,
  //       hasNFC: false,
  //       os: "android",
  //       osTimezone: new Date().getTimezoneOffset(),
  //       osVersion: "14",
  //       ubication: "",
  //     },
  //     requestContent,
  //   };
  //   if (meta == "internal") {
  //     // @ts-ignore
  //     return await window.__encryption.encryptBodyInternalRoute(
  //       body,
  //       ctx.deviceUUID,
  //     );
  //   }
  //   // @ts-ignore
  //   return await window.__encryption.encryptBodyExternalRoute(
  //     body,
  //     ctx.deviceUUID,
  //   );
  // };
  //
  // // @ts-ignore
  // webview.__responseTransformer = async (response, ctx, meta) => {
  //   response.deviceUUID = ctx.webviewContext.deviceUUID;
  //   if (meta == "internal") {
  //     // @ts-ignore
  //     return await window.__encryption.decryptResponseInternalRoute(response);
  //   }
  //   // @ts-ignore
  //   return await window.__encryption.decryptResponseExternalRoute(response);
  // };
  //
  // // @ts-ignore
  // webview.__dataFetcher = async (target, ctx) => {
  //   const paramsToSend = [];
  //
  //   for (const key of Object.keys(ctx.params)) {
  //     paramsToSend.push({
  //       id: key,
  //       value: ctx.params[key],
  //     });
  //   }
  //
  //   const body = await ctx.webviewContext.requestBuilder(
  //     {
  //       storeParams: paramsToSend,
  //     },
  //     ctx,
  //   );
  //
  //   const res = await fetch(target, {
  //     method: "POST",
  //     body: JSON.stringify(body),
  //   });
  //
  //   const data = await ctx.webviewContext.responseTransformer(
  //     await res.json(),
  //     ctx,
  //   );
  //
  //   return {
  //     info: {
  //       type: data?.info?.type,
  //       title: data?.info?.title,
  //       message: data?.info?.message,
  //     },
  //     page: data?.responseContent?.data,
  //   };
  // };
}
