const dragndrop = {};

dragndrop.SCROLL_EDGE = 90;
dragndrop.SCROLL_MAX_SPEED = 16;

dragndrop.item = null;
dragndrop.placeholder = null;
dragndrop.offsetY = 0;
dragndrop.offsetX = 0;

dragndrop.lastClientY = -1;
dragndrop.autoScrollRAF = null;

document.addEventListener("pointerdown", (e) => {
    const grip = e.target.closest("[data-dragndrop-grip]");
    if (!grip) {
        return;
    }
    e.preventDefault();
    dragndrop.listName = grip.dataset.dragndropGrip;
    dragndrop.item = grip.closest(`[data-dragndrop-item="${dragndrop.listName}"]`);
    const rect = dragndrop.item.getBoundingClientRect();
    dragndrop.offsetX = e.clientX - rect.left;
    dragndrop.offsetY = e.clientY - rect.top;
    dragndrop.placeholder = document.createElement("div");
    dragndrop.placeholder.className = "dragndrop-placeholder";
    dragndrop.placeholder.style.height = `${rect.height}px`;
    dragndrop.item.parentNode.insertBefore(
        dragndrop.placeholder,
        dragndrop.item.nextSibling,
    );
    dragndrop.item.classList.add("dragndrop-dragging");
    dragndrop.item.style.width = `${rect.width}px`;
    document.body.appendChild(dragndrop.item);
    dragndrop.updatePos(e.clientX, e.clientY);
    dragndrop.startAutoScroll();
    document.addEventListener("pointermove", dragndrop.onPointerMove);
    document.addEventListener("pointerup", dragndrop.onPointerUp);
    document.addEventListener("pointercancel", dragndrop.onPointerUp);
})

dragndrop.onPointerMove = function(e) {
    e.preventDefault();
    dragndrop.lastClientY = e.clientY;
    dragndrop.updatePos(e.clientX, e.clientY);
    const elUnderPointer = document.elementFromPoint(e.clientX, e.clientY);
    if (!elUnderPointer) {
        return;
    }
    const targetItem = elUnderPointer.closest(
        `[data-dragndrop-item="${dragndrop.listName}"]`
    );
    const targetList = elUnderPointer.closest(
        `[data-dragndrop-list="${dragndrop.listName}"]`
    );
    if (targetItem) {
        const targetRect = targetItem.getBoundingClientRect();
        const targetCenterY = targetRect.top + targetRect.height / 2;
        if (e.clientY < targetCenterY) {
            targetList.insertBefore(dragndrop.placeholder, targetItem);
        } else {
            targetList.insertBefore(
                dragndrop.placeholder,
                targetItem.nextSibling,
            );
        }
    } else if (targetList) {
        const items = Array.from(
            targetList.querySelectorAll(`[data-dragndrop-item="${dragndrop.listName}"]`)
        );
        if (items.length === 0) {
            targetList.appendChild(dragndrop.placeholder);
        }
    }
}

dragndrop.onPointerUp = function(e) {
    e.preventDefault();
    dragndrop.stopAutoScroll();
    dragndrop.item.classList.remove('dragndrop-dragging');
    dragndrop.item.style.width = '';
    dragndrop.item.style.left = '';
    dragndrop.item.style.top = '';
    const targetList = dragndrop.placeholder.closest(
        `[data-dragndrop-list="${dragndrop.listName}"]`
    );
    targetList.insertBefore(dragndrop.item, dragndrop.placeholder);
    dragndrop.placeholder.remove();
    dragndrop.item = null;
    dragndrop.placeholder = null;
    document.removeEventListener('pointermove', dragndrop.onPointerMove);
    document.removeEventListener('pointerup', dragndrop.onPointerUp);
    document.removeEventListener('pointercancel', dragndrop.onPointerUp);
}

dragndrop.updatePos = function(clientX, clientY) {
    dragndrop.item.style.left = `${clientX - dragndrop.offsetX}px`;
    dragndrop.item.style.top = `${clientY - dragndrop.offsetY}px`;
}

dragndrop.autoScrollTick = function() {
    const vh = window.innerHeight;
    let dy = 0;
    if (dragndrop.lastClientY >= 0) {
        if (dragndrop.lastClientY < dragndrop.SCROLL_EDGE) {
            dy = -dragndrop.SCROLL_MAX_SPEED *
                (1 - dragndrop.lastClientY / dragndrop.SCROLL_EDGE);
        } else if (dragndrop.lastClientY > vh - dragndrop.SCROLL_EDGE) {
            dy = dragndrop.SCROLL_MAX_SPEED *
                (1 - (vh - dragndrop.lastClientY) / dragndrop.SCROLL_EDGE);
        }
    }
    if (dy !== 0) {
        window.scrollBy(0, dy);
    }
    dragndrop.autoScrollRAF = requestAnimationFrame(dragndrop.autoScrollTick);
}

dragndrop.startAutoScroll = function() {
    if (dragndrop.autoScrollRAF) return;
    dragndrop.autoScrollRAF = requestAnimationFrame(dragndrop.autoScrollTick);
}

dragndrop.stopAutoScroll = function() {
    if (dragndrop.autoScrollRAF) cancelAnimationFrame(dragndrop.autoScrollRAF);
    dragndrop.autoScrollRAF = null;
    dragndrop.lastClientY = -1;
}
