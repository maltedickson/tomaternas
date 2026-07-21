/* =============================================================================
    Confirm before leaving page
============================================================================= */

let isSubmittingForm = false;

window.addEventListener("beforeunload", (e) => {
    if (isSubmittingForm) {
        return;
    }
    e.preventDefault();
    e.returnValue = true;
});

/* =============================================================================
    Form submission
============================================================================= */

const form = document.getElementById("form-recipe");
form.addEventListener("submit", (e) => {
    isSubmittingForm = true;

    // Dietary tags
    checkboxVegetarian.disabled = false;
    checkboxMilkFree.disabled = false;

    // Ingredients
    const ingrInput = document.querySelector("[name=ingredients]");
    console.log(ingrInput);
    const ingrSections = [];
    Array.from(
        document.querySelectorAll(".ingr-section")
    ).forEach(sectionEl => {
        const heading = sectionEl.querySelector(
            ".ingr-section__heading-input"
        ).value.trim();
        const ingredients = [];
        Array.from(
            sectionEl.querySelectorAll(".ingr"),
        ).forEach(ingrEl => {
            const name = ingrEl.querySelector("[data-name]").innerText.trim();
            const amount = ingrEl.querySelector("[data-amount]").innerText.trim();
            ingredients.push({ name: name, amount: amount });
        });
        ingrSections.push({ heading: heading, ingredients: ingredients });
    })
    ingrInput.value = JSON.stringify(ingrSections)
});

/* =============================================================================
    Image upload
============================================================================= */

const imgInput = document.getElementById("input-img");
const imgPreview = document.querySelector(".img-upload__preview");
const imgUploadContainer = document.querySelector(".img-upload");
const imgUploadLabel = document.querySelector(".img-upload__label");

let selectedImgBlobUrl = null;

function processImgUpload(file) {
    if (!file) {
        return;
    }

    if (!file.type.startsWith('image/')) {
        return;
    }

    if (selectedImgBlobUrl) {
        URL.revokeObjectURL(selectedImgBlobUrl);
    }

    selectedImgBlobUrl = URL.createObjectURL(file);
    imgPreview.src = selectedImgBlobUrl;
    imgUploadContainer.classList.add("has-img");
    imgUploadContainer.classList.add("changed");
}

function restoreImg() {
    const restoreSrc = imgPreview.dataset.restoreSrc || "";
    const hasImg = restoreSrc != "";
    if (hasImg) {
        imgUploadContainer.classList.add("has-img");
    } else {
        imgUploadContainer.classList.remove("has-img");
    }
    imgPreview.src = restoreSrc;
    if (selectedImgBlobUrl) {
        URL.revokeObjectURL(selectedImgBlobUrl);
        selectedImgBlobUrl = null;
    }
    imgInput.value = "";
    imgUploadContainer.classList.remove("changed");
}

imgInput.addEventListener("input", () => {
    processImgUpload(imgInput.files[0]);
});

['dragenter', 'dragover'].forEach(eventName => {
    imgUploadLabel.addEventListener(eventName, (e) => {
        e.preventDefault();
        e.stopPropagation();
        imgUploadLabel.classList.add('dragover');
    }, false);
});

['dragleave', 'drop'].forEach(eventName => {
    imgUploadLabel.addEventListener(eventName, (e) => {
        e.preventDefault();
        e.stopPropagation();
        imgUploadLabel.classList.remove('dragover');
    }, false);
});

imgUploadLabel.addEventListener('drop', (e) => {
    const dt = e.dataTransfer;
    const files = dt.files;
    if (files.length > 0) {
        processImgUpload(files[0]);
    }
}, false);


/* =============================================================================
    Prep time and instructions
============================================================================= */

const prepTimeInput = document.querySelector("[name=prep-time]");
const prepInstructionsContainer =
    document.getElementById("prep-instructions-container");
function showOrHidePrepInstructions() {
    prepInstructionsContainer.hidden = prepTimeInput.value == 0;
}
showOrHidePrepInstructions();

/* =============================================================================
    Servings
============================================================================= */

/** @type {HTMLInputElement[]} customServingsRadioBtn */
const servignsRadioBtns = Array.from(
    document.querySelectorAll("[name=servings]")
);
/** @type {HTMLInputElement} customServingsRadioBtn */
const customServingsRadioBtn = document.getElementById("servings-custom");
/** @type {HTMLInputElement} customServingsRadioBtn */
const customServingsInput = document.querySelector("[name=custom-servings]");

servignsRadioBtns.forEach(radio => {
    radio.addEventListener("input", () => {
        const isSelected = customServingsRadioBtn.checked;
        customServingsInput.disabled = !isSelected;
    })
})

/**
 * @param {KeyboardEvent} e
 */
function customServingsBtnKeydown(e) {
    if (e.key === "Enter") {
        focusCustomServingsInput();
        e.preventDefault();
    }
}

function focusCustomServingsInput() {
    setTimeout(() => {
        customServingsInput.focus();
    }, 0);

}


/* =============================================================================
    Dietary tags
============================================================================= */

const checkboxVegan = document.querySelector("[value=Vegansk]");
const checkboxVegetarian = document.querySelector("[value=Vegetarisk]");
const checkboxMilkFree = document.querySelector("[value=Mjölkfri]");
let hasVeganBeenChecked = false;

function updateDietaryTagsBasedOnVeganState() {
    if (checkboxVegan.checked) {
        hasVeganBeenChecked = true;
        checkboxVegetarian.checked = true;
        checkboxMilkFree.checked = true;
        checkboxVegetarian.disabled = true;
        checkboxMilkFree.disabled = true;
    } else {
        checkboxVegetarian.disabled = false;
        checkboxMilkFree.disabled = false;
        if (hasVeganBeenChecked) {
            checkboxVegetarian.checked = false;
            checkboxMilkFree.checked = false;
        }
    }
}
checkboxVegan.addEventListener("input", updateDietaryTagsBasedOnVeganState);
updateDietaryTagsBasedOnVeganState();

/* =============================================================================
    Ingredients
============================================================================= */

let nextIngredientMenuId = 1;

let draggingIng = null;
let ingPlaceholder = null;
let ingOffsetY = 0;
let ingOffsetX = 0;

let draggingSection = null;
let sectionPlaceholder = null;
let sectionOffsetY = 0;
let sectionOffsetX = 0;

const SCROLL_EDGE = 90;
const SCROLL_MAX_SPEED = 16;

let lastClientY = -1;
let autoScrollRAF = null;

let ingrSectionForDeletion = null;
const modalRemoveIngrSection =
    document.getElementById("modal-remove-ingr-section");

let ingrBeingEdited = null;
const modalEditIngr = document.getElementById("modal-edit-ingr");
const inputEditIngrName = document.getElementById("input-edit-ingr-name");
const inputEditIngrAmount = document.getElementById("input-edit-ingr-amount");
const btnSaveEditIngr = document.getElementById("btn-save-edit-ingr");

function autoScrollTick() {
    const vh = window.innerHeight;
    let dy = 0;
    if (lastClientY >= 0) {
        if (lastClientY < SCROLL_EDGE) {
            dy = -SCROLL_MAX_SPEED * (1 - lastClientY / SCROLL_EDGE);
        } else if (lastClientY > vh - SCROLL_EDGE) {
            dy = SCROLL_MAX_SPEED * (1 - (vh - lastClientY) / SCROLL_EDGE);
        }
    }
    if (dy !== 0) {
        window.scrollBy(0, dy);
    }
    autoScrollRAF = requestAnimationFrame(autoScrollTick);
}

function startAutoScroll() {
    if (autoScrollRAF) return;
    autoScrollRAF = requestAnimationFrame(autoScrollTick);
}

function stopAutoScroll() {
    if (autoScrollRAF) cancelAnimationFrame(autoScrollRAF);
    autoScrollRAF = null;
    lastClientY = -1;
}

/**
  * @param {HTMLElement}
  */
function validateIngredientInputs(el) {
    /** @type {HTMLElement} */
    const container = el.closest(".add-ingr");
    /** @type {HTMLInputElement} */
    const nameInput = container.querySelector("[data-name=name]");
    /** @type {HTMLButtonElement} */
    const button = container.querySelector(".add-ingr__button");

    const name = nameInput.value.trim();
    const isValid = name != "";
    button.disabled = !isValid;
    return isValid;
}

/**
  * @param {KeyboardEvent} e
  * @param {HTMLInputElement} input
  */
function ingredientInputKeydown(e, input) {
    const isTouchDevice = window.matchMedia("(pointer: coarse)").matches;
    const isAmountInput = input.dataset.name == "amount";
    if (e.key === "Enter" && (!isTouchDevice || isAmountInput)) {
        tryAddIngredient(e, input)
    }
}

/**
  * @param {Event} e
  * @param {HTMLElement} trigger
  */
function tryAddIngredient(e, trigger) {
    e.preventDefault();

    if (!validateIngredientInputs(trigger)) {
        return;
    }

    /** @type {HTMLElement} */
    const parent = trigger.parentElement;
    /** @type {HTMLInputElement} */
    const nameInput = parent.querySelector("[data-name=name]");
    /** @type {HTMLInputElement} */
    const amountInput = parent.querySelector("[data-name=amount]");
    /** @type {HTMLButtonElement} */

    const name = nameInput.value;
    const amount = amountInput.value;

    nameInput.value = "";
    amountInput.value = "";
    validateIngredientInputs(trigger);
    nameInput.focus();

    /** @type {HTMLElement} */
    const template = document.getElementById("template-ingr");
    /** @type {HTMLElement} */
    const clone = document.importNode(template.content, true);
    /** @type {HTMLElement} */
    const nameEl = clone.querySelector("[data-name]");
    /** @type {HTMLElement} */
    const amountEl = clone.querySelector("[data-amount]");

    nameEl.innerText = name;
    amountEl.innerText = amount;

    /** @type {HTMLElement} */
    const sectionEl = trigger.closest(".ingr-section");
    const ingredientsContainer =
        sectionEl.querySelector(".ingr-section__ingrs");

    ingredientsContainer.appendChild(clone);
}


/**
  * @param {HTMLButtonElement} toggleButton
  */
function fixIngredientMenuId(toggleButton) {
    const target = toggleButton.getAttribute("popovertarget");
    if (target != null) {
        return;
    }
    const id = `popover-ingr-menu-${nextIngredientMenuId}`;
    nextIngredientMenuId++;
    toggleButton.setAttribute("popovertarget", id);
    const dropdown = toggleButton.closest(".dropdown");
    const menu = dropdown.querySelector(".dropdown__menu");
    menu.setAttribute("id", id);
    setTimeout(() => {
        menu.showPopover();
    }, 0);
}



/**
  * @param {MouseEvent} e
  * @param {HTMLButtonElement} gripButton
  */
function onIngredientGripDown(e, gripButton) {
    /** @type {HTMLElement} */
    e.preventDefault();
    draggingIng = gripButton.closest(".ingr");
    const rect = draggingIng.getBoundingClientRect();
    ingOffsetX = e.clientX - rect.left;
    ingOffsetY = e.clientY - rect.top;

    ingPlaceholder = document.createElement("div");
    ingPlaceholder.className = "ingr-placeholder";
    ingPlaceholder.style.height = `${rect.height}px`;

    draggingIng.parentNode.insertBefore(
        ingPlaceholder,
        draggingIng.nextSibling
    );
    draggingIng.classList.add("dragging");
    draggingIng.style.width = `${rect.width}px`;

    document.body.appendChild(draggingIng);

    updateIngPos(e.clientX, e.clientY);

    startAutoScroll();

    document.addEventListener("pointermove", onIngPointerMove);
    document.addEventListener("pointerup", onIngPointerUp);
    document.addEventListener("pointercancel", onIngPointerUp);
}

/**
  * @param {MouseEvent} e
  * @param {HTMLButtonElement} gripButton
  */
function onSectionGripDown(e, gripButton) {
    /** @type {HTMLElement} */
    e.preventDefault();
    draggingSection = gripButton.closest(".ingr-section");
    const rect = draggingSection.getBoundingClientRect();
    sectionOffsetX = e.clientX - rect.left;
    sectionOffsetY = e.clientY - rect.top;

    sectionPlaceholder = document.createElement("div");
    sectionPlaceholder.className = "section-placeholder";
    sectionPlaceholder.style.height = `${rect.height}px`;

    draggingSection.parentNode.insertBefore(
        sectionPlaceholder,
        draggingSection.nextSibling
    );
    draggingSection.classList.add("dragging");
    draggingSection.style.width = `${rect.width}px`;

    document.body.appendChild(draggingSection);

    updateSectionPos(e.clientX, e.clientY);

    startAutoScroll();

    document.addEventListener("pointermove", onSectionPointerMove);
    document.addEventListener("pointerup", onSectionPointerUp);
    document.addEventListener("pointercancel", onSectionPointerUp);
}

/**
  * @param {number} clientX
  * @param {number} clientY
  */
function updateIngPos(clientX, clientY) {
    draggingIng.style.left = `${clientX - ingOffsetX}px`;
    draggingIng.style.top = `${clientY - ingOffsetY}px`;
}

/**
  * @param {number} clientX
  * @param {number} clientY
  */
function updateSectionPos(clientX, clientY) {
    draggingSection.style.left = `${clientX - sectionOffsetX}px`;
    draggingSection.style.top = `${clientY - sectionOffsetY}px`;
}

/**
  * @param {MouseEvent} e
  */
function onIngPointerMove(e) {
    if (!draggingIng) {
        console.error("no dragging ingredient found");
        return;
    }
    e.preventDefault();
    lastClientY = e.clientY;
    updateIngPos(e.clientX, e.clientY);
    const elUnderPointer = document.elementFromPoint(e.clientX, e.clientY);
    if (!elUnderPointer) {
        return;
    }
    const targetIng = elUnderPointer.closest(".ingr:not(.dragging)");
    const targetList = elUnderPointer.closest(".ingr-section__ingrs");
    if (targetIng) {
        const targetRect = targetIng.getBoundingClientRect();
        const targetCenterY = targetRect.top + targetRect.height / 2;
        if (e.clientY < targetCenterY) {
            targetList.insertBefore(ingPlaceholder, targetIng);
        } else {
            targetList.insertBefore(ingPlaceholder, targetIng.nextSibling);
        }
    } else if (targetList) {
        const ings = [...targetList.querySelectorAll(".ingr:not(.dragging)")];
        if (ings.length === 0) {
            targetList.appendChild(ingPlaceholder);
        }
    }
}

/**
  * @param {MouseEvent} e
  */
function onSectionPointerMove(e) {
    e.preventDefault();
    lastClientY = e.clientY;
    updateSectionPos(e.clientX, e.clientY);
    const elUnderPointer = document.elementFromPoint(e.clientX, e.clientY);
    if (!elUnderPointer) {
        return;
    }
    const targetSection =
        elUnderPointer.closest(".ingr-section:not(.dragging)");
    const targetList = elUnderPointer.closest(".ingr-sections");
    if (targetSection) {
        const targetRect = targetSection.getBoundingClientRect();
        const targetCenterY = targetRect.top + targetRect.height / 2;
        if (e.clientY < targetCenterY) {
            targetList.insertBefore(sectionPlaceholder, targetSection);
        } else {
            targetList.insertBefore(
                sectionPlaceholder,
                targetSection.nextSibling
            );
        }
    } else if (targetList) {
        const sections =
            [...targetList.querySelectorAll(".ingr-section:not(.dragging)")];
        if (sections.length === 0) {
            targetList.appendChild(sectionPlaceholder);
        }
    }
}

/**
  * @param {MouseEvent} e
  */
function onIngPointerUp(e) {
    e.preventDefault();
    stopAutoScroll();
    draggingIng.classList.remove('dragging');
    draggingIng.style.width = '';
    draggingIng.style.left = '';
    draggingIng.style.top = '';

    const targetList = ingPlaceholder.closest(".ingr-section__ingrs");
    targetList.insertBefore(draggingIng, ingPlaceholder);
    ingPlaceholder.remove();

    draggingIng = null;
    ingPlaceholder = null;

    document.removeEventListener('pointermove', onIngPointerMove);
    document.removeEventListener('pointerup', onIngPointerUp);
    document.removeEventListener('pointercancel', onIngPointerUp);
}

/**
  * @param {MouseEvent} e
  */
function onSectionPointerUp(e) {
    e.preventDefault();
    stopAutoScroll();
    draggingSection.classList.remove('dragging');
    draggingSection.style.width = '';
    draggingSection.style.left = '';
    draggingSection.style.top = '';

    const targetList = sectionPlaceholder.closest(".ingr-sections");
    targetList.insertBefore(draggingSection, sectionPlaceholder);
    sectionPlaceholder.remove();

    draggingSection = null;
    sectionPlaceholder = null;

    document.removeEventListener('pointermove', onSectionPointerMove);
    document.removeEventListener('pointerup', onSectionPointerUp);
    document.removeEventListener('pointercancel', onSectionPointerUp);
}

function newIngrSection() {
    /** @type {HTMLElement} */
    const template = document.getElementById("template-ingr-section");
    /** @type {HTMLElement} */
    const clone = document.importNode(template.content, true);
    /** @type {HTMLInputElement} */
    const headingInput = clone.querySelector(".ingr-section__heading-input");
    /** @type {HTMLElement} */
    const container = document.querySelector(".ingr-sections");
    container.appendChild(clone);
    headingInput.focus();
}

/**
  * @param {KeyboardEvent} e
  * @param {HTMLInputElement} input
  */
function onIngrHeadingKeydown(e, input) {
    if (e.key !== "Enter") {
        return;
    }
    e.preventDefault();
    /** @type {HTMLElement} */
    const section = input.closest(".ingr-section");
    /** @type {HTMLInputElement} */
    const ingrNameInput = section.querySelector("[data-name=name]");
    ingrNameInput.focus();
}


/**
  * @param {HTMLElement} trigger
  */
function removeIngr(trigger) {
    const ingr = trigger.closest(".ingr");
    ingr.remove();
}

/**
 * @param {HTMLElement} trigger
 */
function showRemoveIngrSectionDialog(trigger) {
    ingrSectionForDeletion = trigger.closest(".ingr-section");
    modalRemoveIngrSection.showModal();
}

function removeIngrSection() {
    ingrSectionForDeletion.remove();
    ingrSectionForDeletion = null;
    modalRemoveIngrSection.close();
}

/**
* @param {HTMLButtonElement} editButton
*/
function showEditIngrModal(editButton) {
    ingrBeingEdited = editButton.closest(".ingr");
    const name = ingrBeingEdited.querySelector("[data-name]").innerText;
    const amount = ingrBeingEdited.querySelector("[data-amount]").innerText;
    inputEditIngrName.value = name;
    inputEditIngrAmount.value = amount;
    onIngrEditInput();
    modalEditIngr.showModal();
}

function saveIngrEdit() {
    const name = inputEditIngrName.value;
    const amount = inputEditIngrAmount.value;

    const nameEl = ingrBeingEdited.querySelector("[data-name]");
    const amountEl = ingrBeingEdited.querySelector("[data-amount]");

    nameEl.innerText = name;
    amountEl.innerText = amount;

    modalEditIngr.close();
}

/**
* @param {KeyboardEvent} e
* @param {HTMLInputElement} input
*/
function onIngrEditInputKeydown(e, input) {
    const isTouchDevice = window.matchMedia("(pointer: coarse)").matches;
    if (e.key == "Enter" && (!isTouchDevice || input == inputEditIngrAmount)) {
        e.preventDefault();
        const name = inputEditIngrName.value.trim();
        const isValid = name != "";
        if (isValid) {
            saveIngrEdit();
        }
    }
}

/**
* @param {HTMLInputElement} input
*/
function onIngrEditInput() {
    const name = inputEditIngrName.value.trim();
    const isValid = name != "";
    btnSaveEditIngr.disabled = !isValid;
}
