<template>
  <div ref="terminalContainer" class="terminal-container"></div>
</template>

<script setup>
import { ref, onMounted, onBeforeUnmount } from "vue";
import { Terminal } from "xterm";
import { FitAddon } from "xterm-addon-fit";
import "xterm/css/xterm.css";

const props = defineProps(["sessionId"]);
const terminalContainer = ref(null);
let term = null;
let socket = null;
let fitAddon = null;

onMounted(() => {
  term = new Terminal({
    cursorBlink: true,
    fontSize: 14,
    fontFamily: 'Menlo, Monaco, "Courier New", monospace',
    theme: {
      background: "#1e1e1e",
    },
  });

  fitAddon = new FitAddon();
  term.loadAddon(fitAddon);
  term.open(terminalContainer.value);
  fitAddon.fit();

  // Connect to WebSocket
  socket = new WebSocket(`ws://localhost:8080/ws/ssh/${props.sessionId}`);
  socket.binaryType = "arraybuffer";

  socket.onopen = () => {
    term.write("\r\n*** Connected to SSH Session ***\r\n");
  };

  socket.onmessage = (event) => {
    // Handle binary or text data
    if (event.data instanceof ArrayBuffer) {
      term.write(new Uint8Array(event.data));
    } else {
      term.write(event.data);
    }
  };

  socket.onclose = () => {
    term.write("\r\n\x1b[31m*** Connection Closed ***\x1b[0m\r\n");
    // Disable input when closed
    term.options.disableStdin = true;
  };

  socket.onerror = (error) => {
    term.write(`\r\n*** Error: ${error} ***\r\n`);
  };

  term.onData((data) => {
    if (socket && socket.readyState === WebSocket.OPEN) {
      socket.send(data);
    }
  });

  window.addEventListener("resize", handleResize);
});

const handleResize = () => {
  if (fitAddon) fitAddon.fit();
};

onBeforeUnmount(() => {
  window.removeEventListener("resize", handleResize);
  if (socket) socket.close();
  if (term) term.dispose();
});
</script>

<style scoped>
.terminal-container {
  width: 100%;
  height: 100%;
  padding: 10px;
  box-sizing: border-box;
  overflow: hidden;
}
</style>
