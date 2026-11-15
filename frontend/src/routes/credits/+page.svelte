<script lang="ts">
	import { page } from '$app/state';
</script>

<svelte:head><title>Art credits · dnd-os</title></svelte:head>

<!-- Signed-in users get PageShell's <main>. Visitors get none, so this page supplies it. -->
<svelte:element this={page.data.user ? 'div' : 'main'} class="credits">
	<h1>Art credits</h1>
	<section>
		<h2>Maps</h2>
		<p>
			The four sample maps are by Michael (<a href="https://github.com/mbround18/vtt-maps">mbround18</a>). We
			resized and converted them to WebP. They remain under
			<a href="https://creativecommons.org/licenses/by-sa/4.0/">CC BY-SA 4.0</a>.
		</p>
	</section>
	<section>
		<h2>Tokens</h2>
		<p>
			The 20 token icons are by Lorc and Delapouite from
			<a href="https://game-icons.net/">game-icons.net</a>. We recolored them and placed them on discs. They
			use <a href="https://creativecommons.org/licenses/by/3.0/">CC BY 3.0</a>.
		</p>
	</section>
	<p><a href="/ATTRIBUTION.md">File-by-file credits</a></p>
</svelte:element>

<style>
	.credits {
		max-inline-size: 44rem;
	}
	main.credits {
		margin-inline: auto;
		padding: var(--gutter);
	}
	section {
		margin-block: var(--space-5);
	}
	p {
		line-height: 1.5;
	}
</style>
