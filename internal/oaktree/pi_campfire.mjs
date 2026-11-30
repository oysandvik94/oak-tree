import { randomBytes as campfireRandomBytes } from "node:crypto";

const campfireSteeringMarker = "oak-campfire-steer";

export function createCampfireSteering(pi) {
  let run;
  const active = (ctx) => run && !run.signal.aborted && (!ctx || ctx.signal === run.signal) ? run : undefined;
  const reset = () => { run = undefined; };

  pi.on("agent_start", (_event, ctx) => {
    const signal = ctx.signal;
    run = ctx.mode === "tui" && signal && !signal.aborted
      ? { id: campfireRandomBytes(24).toString("hex"), signal, accepting: false, replies: new Map() }
      : undefined;
  });
  pi.on("agent_end", reset);
  pi.on("agent_settled", reset);
  pi.on("session_shutdown", reset);

  pi.on("turn_end", (event, ctx) => {
    const current = active(ctx);
    if (!current) return;
    current.accepting = false;
    if (event.outcome !== "completed") return;
    const entries = [];
    for (const [id, reply] of current.replies) {
      if (!reply.pending) continue;
      reply.pending = false;
      // The marker lets Pi continue even after a final answer. Only the live run's
      // request context can see the reply text, including if this run is aborted.
      entries.push({ type: "custom_message", customType: campfireSteeringMarker, content: "[Campfire steering marker]", display: false, details: id });
    }
    if (entries.length) return { entries: [...event.entries, ...entries], continue: true };
  });

  pi.on("context_with_system", (event, ctx) => {
    const current = active(ctx);
    if (current) current.accepting = true;
    const isMarker = (message) => message.role === "custom" && message.customType === campfireSteeringMarker;
    if (!event.messages.some(isMarker)) return;
    return {
      messages: event.messages.flatMap((message) => {
        if (!isMarker(message)) return [message];
        const reply = current?.replies.get(message.details);
        return reply && !reply.pending
          ? [{ role: "user", timestamp: message.timestamp, content: [{ type: "text", text: reply.text }] }]
          : [];
      }),
    };
  });

  return {
    runID(ctx) { return active(ctx)?.id; },
    queue(request) {
      const current = active();
      if (!current || request.runId !== current.id) return { ok: false, error: "closed" };
      if (typeof request.requestId !== "string" || !/^[0-9a-f]{32}$/.test(request.requestId) || typeof request.text !== "string" || !request.text.trim() || request.text.length > 5000) return { ok: false, error: "invalid" };
      const existing = current.replies.get(request.requestId);
      if (existing) return existing.text === request.text ? { ok: true } : { ok: false, error: "invalid" };
      if (!current.accepting) return { ok: false, error: "busy" };
      if (current.replies.size >= 32) return { ok: false, error: "full" };
      current.replies.set(request.requestId, { text: request.text, pending: true });
      return { ok: true };
    },
  };
}
