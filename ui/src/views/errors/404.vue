<template>
	<div class="error-page">
		<p class="text-faded">
			Sorry, nothing here...
			<strong>(404)</strong>
		</p>
		<n-button type="primary" ghost @click="onGoBack">Go back</n-button>
	</div>
</template>

<script>
	import { defineComponent } from 'vue'
	import { useRouter } from 'vue-router'
	import { NButton } from 'naive-ui'

	export default defineComponent({
		name: 'Error404',
		components: { NButton },
		setup() {
			const router = useRouter()
			const onGoBack = () => {
				router.push('/')
			}
			return {
				onGoBack,
			}
		},
	})
</script>

<style scoped lang="scss">
	.error-page {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 16px;
		min-height: 100vh;
		text-align: center;

		.text-faded {
			opacity: 0.6;
		}
	}
</style>
