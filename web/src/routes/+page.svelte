<script lang="ts">
  let value = 0;

  async function increment() {
    const r = await fetch('/increment', { method: 'POST' });
    const data = await r.json();
    if (data.value !== undefined) value = Number(data.value);
  }
</script>

<main style="display:grid;gap:1rem;place-items:start;max-width:560px;padding:2rem;">
  <button on:click={increment} style="padding:.6rem 1rem;border-radius:.5rem;border:1px solid #ccc;">
    Increment
  </button>
  <p>Value: {value}</p>
</main>
