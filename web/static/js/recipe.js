const dialogEditReview = document.getElementById("dialog-edit-review");
const reviewEditForm = document.querySelector(".review-form");

function showReviewEditForm() {
    reviewEditForm.reset();
    dialogEditReview.showModal();
}

function cancelReviewEdit() {
    dialogEditReview.close();
    reviewEditForm.reset();
}

function setCommentEditState(commentId, isEdit) {
    const commentElement = document.getElementById(`comment-${commentId}`);
    const editForm = commentElement.querySelector("[data-edit-form]");
    if (isEdit) {
        editForm.reset();
        commentElement.classList.add("comment--edit");
        const textarea = editForm.querySelector("textarea");
        setTimeout(() => {
            const computed = window.getComputedStyle(textarea);
            const borderTop = parseFloat(computed.borderTopWidth);
            const borderBottom = parseFloat(computed.borderBottomWidth);
            textarea.style.height = textarea.scrollHeight + borderTop + borderBottom + "px";
        }, 0);
    } else {
        commentElement.classList.remove("comment--edit");
        editForm.reset();
    }
}
