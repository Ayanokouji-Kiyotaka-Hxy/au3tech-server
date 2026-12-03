/** 读文件为 UTF-8 文本 */
export const readFileAsText = (file: File): Promise<string> => {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = () => resolve(String(reader.result ?? ''));
    reader.onerror = () => reject(reader.error);
    reader.readAsText(file, 'utf-8');
  });
};

/** 出发浏览器下载 */
export const downloadText = (filename: string, content: string, mimeType = 'text/plain') => {
  const blob = new Blob([content], { type: `${mimeType};charset=utf-8` });
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = filename;
  a.style.display = 'none';
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
  setTimeout(() => URL.revokeObjectURL(url), 1000);
};

/** 触发浏览器下载二进制文件（ZIP 等） */
export const downloadBlob = (filename: string, blob: Blob) => {
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url;
  a.download = filename;
  a.style.display = 'none';
  document.body.appendChild(a);
  a.click();
  document.body.removeChild(a);
  setTimeout(() => URL.revokeObjectURL(url), 1000);
};

/**
 * 解析二进制响应里的后端错误信息。
 * 下载类接口用 responseType=blob，后端返回的 { error } 也是 Blob，需要读出文本。
 */
export const readBlobError = async (blob: Blob): Promise<string> => {
  try {
    const text = await blob.text();
    const parsed = JSON.parse(text) as { error?: string };
    if (parsed && typeof parsed.error === 'string' && parsed.error) return parsed.error;
    return text.slice(0, 200);
  } catch {
    return '';
  }
};
