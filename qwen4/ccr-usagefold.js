// claude-code-router transformer: fold a stream's trailing usage chunk into its
// finish_reason chunk.
//
// With stream_options.include_usage, OpenAI-style servers (seppia included)
// send token usage in a separate last chunk with empty `choices`, after the
// chunk that carries finish_reason. ccr 2.0.0 builds Anthropic's final
// message_delta from the finish_reason chunk and stops reading, so the usage
// is lost and Claude Code sees 0 input tokens (context meter stuck at 0%).
// This holds the finish_reason chunk back until the usage chunk arrives and
// sends them as one.
//
// The finish_reason chunk also arrives with an empty `delta`, and ccr's
// `reasoning` transformer drops every chunk whose delta is empty, so the stop
// reason was lost too (a tool call ended as end_turn). The chunk is sent with
// `delta.content = ""`, which carries no text. List this transformer after
// `reasoning` in `use`: response transformers run in reverse order.
class UsageFold {
  name = "usagefold";

  constructor(options) {
    this.options = options;
  }

  async transformResponseOut(response) {
    const type = response.headers.get("Content-Type") || "";
    if (!type.includes("text/event-stream") || !response.body) return response;

    const dec = new TextDecoder();
    const enc = new TextEncoder();
    let buf = "";
    let held = null; // the finish_reason chunk, waiting for usage
    const send = (c, obj) => c.enqueue(enc.encode(`data: ${JSON.stringify(obj)}\n\n`));
    const release = (c) => {
      if (held) {
        const ch = held.choices[0];
        if (!ch.delta || Object.keys(ch.delta).length === 0) ch.delta = { content: "" };
        send(c, held);
      }
      held = null;
    };

    const line = (c, raw) => {
      const l = raw.replace(/\r$/, "");
      if (l === "") return;
      if (!l.startsWith("data:")) {
        c.enqueue(enc.encode(l + "\n\n"));
        return;
      }
      const data = l.slice(5).trim();
      if (data === "[DONE]") {
        release(c);
        c.enqueue(enc.encode("data: [DONE]\n\n"));
        return;
      }
      let obj;
      try {
        obj = JSON.parse(data);
      } catch {
        release(c);
        c.enqueue(enc.encode(l + "\n\n"));
        return;
      }
      const choices = obj.choices || [];
      if (held && obj.usage && choices.length === 0) {
        held.usage = obj.usage;
        release(c);
        return;
      }
      release(c);
      if (choices[0]?.finish_reason && !obj.usage) {
        held = obj;
        return;
      }
      send(c, obj);
    };

    const fold = new TransformStream({
      transform(chunk, c) {
        buf += dec.decode(chunk, { stream: true });
        let i;
        while ((i = buf.indexOf("\n")) >= 0) {
          line(c, buf.slice(0, i));
          buf = buf.slice(i + 1);
        }
      },
      flush(c) {
        buf += dec.decode();
        if (buf) line(c, buf);
        release(c);
      },
    });

    return new Response(response.body.pipeThrough(fold), {
      status: response.status,
      statusText: response.statusText,
      headers: response.headers,
    });
  }
}

module.exports = UsageFold;
