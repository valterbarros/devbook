window.addEventListener('submit', async (event) => {
  event.preventDefault();

  const form = event.target;
  const formData = new FormData(form);
  const data = Object.fromEntries(formData.entries());

  console.log(data);
  

  if (data.password !== data.confirmPassword) {
    alert('Passwords do not match');
    return;
  }

  try {
    const response = await fetch('/users', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify(data),
    });

    if (!response.ok) {
      throw new Error('Failed to create user');
    }

    const result = await response.json();
    console.log('User created:', result);
    // Optionally, redirect or show a success message
  } catch (error) {
    console.error('Error:', error);
    // Optionally, show an error message to the user
  }
});
