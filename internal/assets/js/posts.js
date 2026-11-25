window.addEventListener('DOMContentLoaded', function() {
  const likeButtons = document.querySelectorAll('.like-button');
  likeButtons.forEach(button => {
    button.addEventListener('click', function() {
      const parent = this.closest('div');
      const postId = parent.dataset.postId;
      const isLiked = parent.dataset.liked === 'true';
      const url = isLiked ? `/posts/${postId}/unlike` : `/posts/${postId}/like`;

      fetch(url, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json'
        }
      })
      .then((response) => {
        if (response.ok) {
          if (isLiked) {
            parent.dataset.liked = 'false';
            this.classList.remove('liked');
            this.nextElementSibling.textContent = parseInt(this.nextElementSibling.textContent) - 1
          } else {
            this.nextElementSibling.textContent = parseInt(this.nextElementSibling.textContent) + 1
            parent.dataset.liked = 'true';
            this.classList.add('liked');
          }
          parent.dataset.liked = (!isLiked).toString();
        } else {
          console.error('Error updating like status:', data.message);
        }
      })
      .catch(error => {
        console.error('Error:', error);
      });
    });
  });
  
  const deleteButtons = document.querySelectorAll('.delete-post');
  deleteButtons.forEach(button => {
    button.addEventListener('click', function() {
      const parent = this.closest('div');
      const postId = parent.dataset.postId;
      const url = `/posts/${postId}`;

      if (!confirm("Are you sure you want to delete this post?")) {
        return;
      }

      fetch(url, {
        method: 'DELETE',
        headers: {
          'Content-Type': 'application/json'
        }
      })
      .then((response) => {
        if (response.ok) {
          window.location.reload();
        } else {
          console.error('Error updating like status:', data.message);
        }
      })
      .catch(error => {
        console.error('Error:', error);
      });
    });
  });
});
