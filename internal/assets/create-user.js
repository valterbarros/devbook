window.addEventListener('submit', async (event) => {
  const form = event.target;
  const formData = new FormData(form);
  const data = Object.fromEntries(formData.entries());

  if (data.password !== data.confirmPassword) {
    event.preventDefault();
    alert('Passwords do not match');
    return;
  }
});
