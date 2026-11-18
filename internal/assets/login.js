window.addEventListener('submit', async (event) => {
  event.preventDefault();

  const form = event.target;
  const formData = new FormData(form);
  const data = Object.fromEntries(formData.entries());

  try {
    const response = await fetch('/login', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(data),
    });

    if (!response.ok) {
      throw new Error('Failed to login');
    }

    const result = await response.json();
    console.log('User logged:', result);
    // Optionally, redirect or show a success message
    // window.location.assign('/home')
  } catch (error) {
    console.error('Error:', error);
    // Optionally, show an error message to the user
  }
});
