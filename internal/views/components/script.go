package components

// ActionScript contains JavaScript for handling action selection
const ActionScript = `
function handleActionSelect(selectElement) {
	const action = selectElement.value;
	if (!action) return;
	
	const path = selectElement.dataset.path;
	const name = selectElement.dataset.name;
	const isDir = selectElement.dataset.isDir === 'true';
	
	// Send action to server
	fetch('/api/actions/enqueue', {
		method: 'POST',
		headers: {
			'Content-Type': 'application/json',
		},
		body: JSON.stringify({
			path: path,
			name: name,
			is_dir: isDir,
			action: action,
		}),
	})
	.then(response => {
		if (!response.ok) {
			throw new Error('Failed to enqueue action');
		}
		return response.json();
	})
	.then(data => {
		// Show success message
		showNotification('Action "' + action + '" queued for ' + name, 'success');
		// Reset dropdown
		selectElement.value = '';
	})
	.catch(error => {
		console.error('Error:', error);
		showNotification('Failed to queue action: ' + error.message, 'error');
		// Reset dropdown
		selectElement.value = '';
	});
}

function showNotification(message, type) {
	// Remove existing notification
	const existing = document.querySelector('.notification');
	if (existing) {
		existing.remove();
	}
	
	// Create notification element
	const notification = document.createElement('div');
	notification.className = 'notification notification-' + type;
	notification.textContent = message;
	document.body.appendChild(notification);
	
	// Auto-remove after 3 seconds
	setTimeout(() => {
		notification.classList.add('fade-out');
		setTimeout(() => notification.remove(), 300);
	}, 3000);
}
`
