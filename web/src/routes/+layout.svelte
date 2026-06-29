<script lang="ts">
  import "../app.css";

  let { children } = $props();
</script>

<svelte:head>
  <title>exo topology</title>
</svelte:head>

{@render children()}
