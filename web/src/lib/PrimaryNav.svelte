<script lang="ts">
  import { page } from "$app/state";

  const links = [
    { href: "/", label: "TOPOLOGY" },
    { href: "/deploy", label: "MODEL DEPLOY" }
  ];
</script>

<nav class="primary-nav" aria-label="Primary navigation">
  {#each links as link}
    <a href={link.href} aria-current={page.url.pathname === link.href ? "page" : undefined}>
      {link.label}
    </a>
  {/each}
</nav>
