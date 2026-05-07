interface Info { type?: "success" | "error", title?: string, message?: string }

const downloadQuotation = (response: any): Info => {
  if (!response?.responseContent?.file) return response.info;
  const fileString = response.responseContent.file;
  const binaryString = window.atob(fileString);
  const fileName = "detalle de credito.pdf"

  const bytes = new Uint8Array(binaryString.length);
  for (let i = 0; i < binaryString.length; i++) {
    bytes[i] = binaryString.charCodeAt(i);
  }

  const blob = new Blob([bytes], { type: 'application/pdf' });

  const link = document.createElement('a');
  link.href = window.URL.createObjectURL(blob);
  link.download = fileName;

  link.click();

  window.URL.revokeObjectURL(link.href);
  return response.info;
}

const shareQuotation = (response: any): Info => {
  return response.info;
}

export {
  shareQuotation,
  downloadQuotation
}
