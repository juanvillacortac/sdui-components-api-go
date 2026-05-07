const parseDate = (dateStr: string): Date | null => {
  const [year, month, day] = dateStr.split("-").map(Number);
  const d = new Date(year, month - 1, day);
  if (!isValidDate(d)) return null;
  return d;
};

const isValidDate = (d: Date): boolean => !isNaN(d.getTime());

const parseDateBrowser = (dateStr: string | number, format: string): string => {
  if (!format) return "";
  if (typeof dateStr === "number") {
    dateStr = formatDate(new Date(dateStr), format);
  }
  const parts = dateStr.split("/");
  const formatParts = format.toLowerCase().split("/");
  const day = parts[formatParts.indexOf("dd")];
  const month = parts[formatParts.indexOf("mm")];
  const year = parts[formatParts.indexOf("yyyy")];
  return day && month && year ? `${year}-${month.padStart(2, "0")}-${day.padStart(2, "0")}` : dateStr;
};

const formatDate = (date: Date, format: string): string => {
  const day = date.getDate().toString().padStart(2, "0");
  const month = (date.getMonth() + 1).toString().padStart(2, "0");
  const year = date.getFullYear().toString();
  return format.toLowerCase().replace("dd", day).replace("mm", month).replace("yyyy", year);
};

const validateAndFormatDate = (inputValue: string, dateFormat?: string): string => {
  if (!dateFormat) return inputValue;
  const parsedDate = parseDate(inputValue);
  return parsedDate ? formatDate(parsedDate, dateFormat) : inputValue;
};

export {
  isValidDate,
  parseDate,
  parseDateBrowser,
  validateAndFormatDate,
};
