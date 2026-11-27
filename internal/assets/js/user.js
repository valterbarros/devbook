document.querySelector("#stop-follow")?.addEventListener("click", function() {
  const userId = this.getAttribute("data-user-id");

  fetch(`/users/${userId}/unfollow`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json"
    }
  })
  .then(response => {
    if (response.ok) {
      window.location.reload();
    }
  })
  .catch(error => {
    console.error("Error:", error);
  });
});

document.querySelector("#follow")?.addEventListener("click", function() {
  const userId = this.getAttribute("data-user-id");

  fetch(`/users/${userId}/follow`, {
    method: "POST",
    headers: {
      "Content-Type": "application/json"
    }
  })
  .then(response => {
    if (response.ok) {
      window.location.reload();
    }
  })
  .catch(error => {
    console.error("Error:", error);
  });
});

document.querySelector("#delete-user")?.addEventListener("click", function(e) {
  const userId = e.target.getAttribute("data-user-id");

  fetch(`/users/${userId}`, {
    method: "DELETE",
    headers: {
      "Content-Type": "application/json"
    }
  })
  .then(response => {
    if (response.ok) {
      window.location.reload();
    }
  })
  .catch(error => {
    console.error("Error:", error);
  });
});
