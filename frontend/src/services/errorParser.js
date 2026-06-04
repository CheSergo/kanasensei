async function readBody(res) {
  const contentType = res.headers.get("content-type") || "";
  if (contentType.includes("application/json")) {
    return res.json().catch(() => null);
  }
  return res.text().catch(() => "");
}

function errorToMessage(errVal) {
  if (!errVal) return null;

  // "invalid authentication credentials"
  if (typeof errVal === "string") return errVal;

  // { password: "must be ..." }
  if (typeof errVal === "object" && !Array.isArray(errVal)) {
    const parts = Object.entries(errVal)
      .map(([k, v]) => `${k}: ${String(v)}`);
    return parts.join(", ");
  }

  return String(errVal);
}

export async function throwIfNotOk(res) {
  if (res.ok) return;
  const body = await readBody(res);
  const msg = (body && body.error) ? errorToMessage(body.error) : `HTTP ${res.status}`;
  const err = new Error(msg);
  err.status = res.status;
  err.payload = body;
  throw err;
}
