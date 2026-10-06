const MAX_EDGE = 512;

export function cardHasResume(card: { has_resume?: boolean; resume_url?: string }) {
  return Boolean(card.has_resume || card.resume_url);
}

/** Resize a profile photo in the browser so deck images stay small. */
export async function prepareAvatar(file: File): Promise<{ body: Blob; contentType: string }> {
  let bitmap: ImageBitmap;
  try {
    bitmap = await createImageBitmap(file);
  } catch {
    throw new Error("Could not read that image");
  }
  try {
    const scale = Math.min(1, MAX_EDGE / Math.max(bitmap.width, bitmap.height));
    const width = Math.max(1, Math.round(bitmap.width * scale));
    const height = Math.max(1, Math.round(bitmap.height * scale));
    const canvas = document.createElement("canvas");
    canvas.width = width;
    canvas.height = height;
    const ctx = canvas.getContext("2d");
    if (!ctx) throw new Error("Could not process that image");
    ctx.drawImage(bitmap, 0, 0, width, height);
    const webp = await canvasBlob(canvas, "image/webp", 0.85);
    if (webp && webp.type === "image/webp") return { body: webp, contentType: "image/webp" };
    const jpeg = await canvasBlob(canvas, "image/jpeg", 0.85);
    if (!jpeg) throw new Error("Could not process that image");
    return { body: jpeg, contentType: "image/jpeg" };
  } finally {
    bitmap.close();
  }
}

function canvasBlob(canvas: HTMLCanvasElement, type: string, quality: number) {
  return new Promise<Blob | null>((resolve) => canvas.toBlob((blob) => resolve(blob), type, quality));
}
