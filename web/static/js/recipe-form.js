/* =============================================================================
    Constants
============================================================================= */

const TAG_VEGAN = "Vegansk";
const TAG_VEGETARIAN = "Vegetarisk";
const TAG_MILK_FREE = "Mjölkfri";

/* =============================================================================
    Variables
============================================================================= */

let isSubmittingForm = false;

let selectedImgBlobUrl = null;

let hasVeganBeenChecked = false;

let nextIngredientMenuId = 1;
let ingrSectionForDeletion = null;
let ingrBeingEdited = null;

/* =============================================================================
    Code executed on startup
============================================================================= */

setup();

/* =============================================================================
    Document and window event listeners
============================================================================= */

window.addEventListener("beforeunload", (e) => {
    if (isSubmittingForm) {
        return;
    }
    e.preventDefault();
    e.returnValue = true;
});

document.addEventListener("submit", (e) => {
    if (!e.target.matches("#form-recipe")) {
        return;
    }

    {
        const checkboxVegetarian = getCheckboxVegetarian();
        const checkboxMilkFree = getCheckboxMilkFree();
        if (checkboxVegetarian) {
            checkboxVegetarian.disabled = false;
        }
        if (checkboxMilkFree) {
            checkboxMilkFree.disabled = false;
        }
    }

    const ingrSections = [];

    getIngrSections().forEach(sectionEl => {
        const headingInput = sectionEl.querySelector(".ingr-section__heading-input");
        const heading = headingInput ? headingInput.value.trim() : "";

        const ingredients = [];
        getIngrsInSection(sectionEl).forEach(ingrEl => {
            const nameEl = ingrEl.querySelector("[data-name]");
            const amountEl = ingrEl.querySelector("[data-amount]");

            const name = nameEl ? nameEl.innerText.trim() : "";
            const amount = amountEl ? amountEl.innerText.trim() : "";

            ingredients.push({ Name: name, Amount: amount });
        });

        ingrSections.push({ Heading: heading, Ingredients: ingredients });
    });

    const ingrInput = getIngrInput();
    ingrInput.value = JSON.stringify(ingrSections);

    validateForm();

    const form = getForm();

    if (!form.checkValidity()) {
        e.preventDefault();
        form.reportValidity();
    }

    isSubmittingForm = true;
});

/* =============================================================================
    Validation functions
============================================================================= */

function validateForm() {
    validateCookTime();
    validateMealTypeTags();
    validateIngrs();
}

function validateCookTime() {
    const input = getCookTimeInput();
    const isValid = input.value > 0;
    if (isValid) {
        input.setCustomValidity("");
    } else {
        input.setCustomValidity("Måste vara större än 0.");
    }
}

function validateMealTypeTags() {
    const checkboxes = getMealTypeTags();
    const isAnyChecked = checkboxes.some(checkbox => checkbox.checked)
    const isValid = isAnyChecked;
    const first = checkboxes[0];
    if (isValid) {
        first.setCustomValidity("");
    } else {
        first.setCustomValidity("Receptet måste ha minst en måltidstyp");
    }
}

function validateIngrs() {
    const sections = getIngrSections();
    const ingrHiddenInput = getIngrHiddenInput();
    if (sections.length > 0) {
        ingrHiddenInput.setCustomValidity("");
    } else {
        ingrHiddenInput.setCustomValidity("Receptet måste ha minst en ingrediens")
    }
    for (let i = 0; i < sections.length; i++) {
        const section = sections[i];
        const headingInput = getHeadingInputInIngrSection(section)
        if (i == 0 || headingInput.value.trim().length > 0) {
            headingInput.setCustomValidity("");
        } else {
            headingInput.setCustomValidity(
                "Alla förutom den första sektionen måste ha en rubrik"
            );
        }
        const ingrHiddenInput = getIngrHiddenInputInSection(section);
        const ingrs = getIngrsInSection(section);
        if (ingrs.length > 0) {
            ingrHiddenInput.setCustomValidity("");
        } else {
            ingrHiddenInput.setCustomValidity(
                "Varje ingredienssektion måste ha minst en ingrediens"
            );
        }
    }
}

/* =============================================================================
    Functions
============================================================================= */

function setup() {
    showOrHidePrepInstructions();
    updateDietaryTagsBasedOnVeganState();
    new MutationObserver(validateIngrs).observe(
        getIngrSectionsContainer(),
        {
            childList: true,
            subtree: true,
            characterData: true,
        },
    );
}

/* ---- Img upload ---------------------------------------------------------- */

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
    const imgPreview = getImgPreview();
    const imgContainer = getImgContainer();
    imgPreview.src = selectedImgBlobUrl;
    imgContainer.classList.add("has-img");
    imgContainer.classList.add("changed");
}

function restoreImg() {
    const imgPreview = getImgPreview();
    const imgInput = getImgInput();
    const container = getImgContainer();
    const restoreSrc = imgPreview.dataset.restoreSrc || "";
    const hasImg = restoreSrc != "";
    if (hasImg) {
        container.classList.add("has-img");
    } else {
        container.classList.remove("has-img");
    }
    imgPreview.src = restoreSrc;
    if (selectedImgBlobUrl) {
        URL.revokeObjectURL(selectedImgBlobUrl);
        selectedImgBlobUrl = null;
    }
    imgInput.value = "";
    container.classList.remove("changed");
}

function onImgInput() {
    processImgUpload(getImgInput().files[0]);
}

function onDraggingImgLabel(e) {
    e.preventDefault();
    e.stopPropagation();
    getImgLabel().classList.add('dragover');
}

function onStopDraggingImgLabel(e) {
    e.preventDefault();
    e.stopPropagation();
    getImgLabel().classList.remove('dragover');
}

function onImgLabelDrop(e) {
    onStopDraggingImgLabel(e);
    const dt = e.dataTransfer;
    const files = dt.files;
    if (files.length > 0) {
        processImgUpload(files[0]);
    }
}

/* ---- Prep time & instructions -------------------------------------------- */

function showOrHidePrepInstructions() {
    const shouldIncludeInstructions = getPrepTimeInput().value != 0;
    getPrepInstructionsContainer().hidden = !shouldIncludeInstructions;
}

/* ---- Dietary tags -------------------------------------------------------- */

function updateDietaryTagsBasedOnVeganState() {
    const checkboxVegan = getCheckboxVegan();
    const checkboxVegetarian = getCheckboxVegetarian();
    const checkboxMilkFree = getCheckboxMilkFree();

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

function onDietaryTagInput(inputEl) {
    if (inputEl.value === TAG_VEGAN) {
        updateDietaryTagsBasedOnVeganState();
    }
}

function enableDietaryTagInputs() {
    const checkboxVegetarian = getCheckboxVegetarian();
    const checkboxMilkFree = getCheckboxMilkFree();
    if (checkboxVegetarian) checkboxVegetarian.disabled = false;
    if (checkboxMilkFree) checkboxMilkFree.disabled = false;
}

/* ---- Servings ------------------------------------------------------------ */

function customServingsBtnKeydown(e) {
    if (e.key === "Enter") {
        focusCustomServingsInput();
        e.preventDefault();
    }
}

function focusCustomServingsInput() {
    setTimeout(() => {
        getCustomServingsInput().focus();
    }, 0);
}

function onServingsRadioBtnInput() {
    const customServingsRadioBtn = getCustomServingsRadioBtn();
    const customServingsInput = getCustomServingsInput();

    const isSelected = customServingsRadioBtn.checked;
    customServingsInput.disabled = !isSelected;
}

/* ---- Ingredients --------------------------------------------------------- */

function validateIngredientInputs(el) {
    const container = el.closest(".add-ingr");
    const nameInput = container.querySelector("[data-name=name]");
    const button = container.querySelector(".add-ingr__button");
    const name = nameInput.value.trim();
    const isValid = name != "";
    button.disabled = !isValid;
    return isValid;
}

function ingredientInputKeydown(e, input) {
    const isTouchDevice = window.matchMedia("(pointer: coarse)").matches;
    const isAmountInput = input.dataset.name == "amount";
    if (e.key === "Enter" && (!isTouchDevice || isAmountInput)) {
        tryAddIngredient(e, input)
    }
}

function tryAddIngredient(e, trigger) {
    e.preventDefault();
    if (!validateIngredientInputs(trigger)) {
        return;
    }
    const parent = trigger.parentElement;
    const nameInput = parent.querySelector("[data-name=name]");
    const amountInput = parent.querySelector("[data-name=amount]");
    const name = nameInput.value;
    const amount = amountInput.value;
    nameInput.value = "";
    amountInput.value = "";
    validateIngredientInputs(trigger);
    nameInput.focus();
    const template = document.getElementById("template-ingr");
    const clone = document.importNode(template.content, true);
    const nameEl = clone.querySelector("[data-name]");
    const amountEl = clone.querySelector("[data-amount]");
    nameEl.innerText = name;
    amountEl.innerText = amount;
    const sectionEl = trigger.closest(".ingr-section");
    const ingredientsContainer =
        sectionEl.querySelector(".ingr-section__ingrs");
    ingredientsContainer.appendChild(clone);
}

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

function newIngrSection() {
    const template = document.getElementById("template-ingr-section");
    const clone = document.importNode(template.content, true);
    const headingInput = clone.querySelector(".ingr-section__heading-input");
    const container = document.querySelector(".ingr-sections");
    container.appendChild(clone);
    headingInput.focus();
}

function onIngrHeadingKeydown(e, input) {
    if (e.key !== "Enter") {
        return;
    }
    e.preventDefault();
    const section = input.closest(".ingr-section");
    const ingrNameInput = section.querySelector("[data-name=name]");
    ingrNameInput.focus();
}

function removeIngr(trigger) {
    const ingr = trigger.closest(".ingr");
    ingr.remove();
}

function showRemoveIngrSectionDialog(trigger) {
    ingrSectionForDeletion = trigger.closest(".ingr-section");
    getRemoveIngrSectionModal().showModal();
}

function removeIngrSection() {
    ingrSectionForDeletion.remove();
    ingrSectionForDeletion = null;
    getRemoveIngrSectionModal().close();
}

function showEditIngrModal(editButton) {
    ingrBeingEdited = editButton.closest(".ingr");
    const name = ingrBeingEdited.querySelector("[data-name]").innerText;
    const amount = ingrBeingEdited.querySelector("[data-amount]").innerText;
    getEditIngrNameInput().value = name;
    getEditIngrAmountInput().value = amount;
    onIngrEditInput();
    getEditIngrModal().showModal();
}

function saveIngrEdit() {
    const name = getEditIngrNameInput().value;
    const amount = getEditIngrAmountInput().value;
    const nameEl = ingrBeingEdited.querySelector("[data-name]");
    const amountEl = ingrBeingEdited.querySelector("[data-amount]");
    nameEl.innerText = name;
    amountEl.innerText = amount;
    getEditIngrModal().close();
}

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

function onIngrEditInput() {
    const name = getEditIngrNameInput().value.trim();
    const isValid = name != "";
    getSaveEditIngrBtn().disabled = !isValid;
}


/* =============================================================================
    Functions for getting elements
============================================================================= */

function getForm() {
    return document.getElementById("form-recipe")
}

/* ---- Img ----------------------------------------------------------------- */

function getImgInput() {
    return document.getElementById("input-img");
}
function getImgPreview() {
    return document.querySelector(".img-upload__preview");
}
function getImgContainer() {
    return document.querySelector(".img-upload");
}
function getImgLabel() {
    return document.querySelector(".img-upload__label");
}

/* ---- Prep time ----------------------------------------------------------- */

function getCookTimeInput() {
    return document.querySelector(`[name="cook-time"]`);
}

/* ---- Prep time & instructions -------------------------------------------- */

function getPrepTimeInput() {
    return document.querySelector("[name=prep-time]");
}
function getPrepInstructionsInput() {
    return document.querySelector(`[name=prep-instructions]`);
}
function getPrepInstructionsContainer() {
    return document.getElementById("prep-instructions-container");
}

/* ---- Meal type tags ------------------------------------------------------ */

function getMealTypeTags() {
    return Array.from(document.querySelectorAll(`[name="meal-types[]"]`));
}

/* ---- Dietary tags -------------------------------------------------------- */

function getCheckboxVegan() {
    return document.querySelector(`[name="diets[]"][value="${TAG_VEGAN}"]`);
}
function getCheckboxVegetarian() {
    return document.querySelector(`[name="diets[]"][value="${TAG_VEGETARIAN}"]`);
}
function getCheckboxMilkFree() {
    return document.querySelector(`[name="diets[]"][value="${TAG_MILK_FREE}"]`);
}

/* ---- Servings ------------------------------------------------------------ */

function getServingsRadioBtns() {
    return document.querySelectorAll("[name=servings]");
}
function getCustomServingsRadioBtn() {
    return document.getElementById("servings-custom");
}
function getCustomServingsInput() {
    return document.querySelector("[name=custom-servings]");
}

/* ---- Ingredients --------------------------------------------------------- */

function getIngrInput() {
    return document.querySelector(`[name="ingredients"]`);
}

function getIngrHiddenInput() {
    return document.querySelector(`.ingr-hidden-input`);
}

function getIngrSectionsContainer() {
    return document.querySelector(`.ingr-sections`);
}

function getIngrSections() {
    return Array.from(document.querySelectorAll(".ingr-section"));
}

function getHeadingInputInIngrSection(section) {
    return section.querySelector(".ingr-section__heading-input");
}

function getIngrHiddenInputInSection(section) {
    return section.querySelector(".ingr-section__ingr-hidden-input");
}

function getIngrNameElsInSection(section) {
    return Array.from(
        section.querySelectorAll(`[data-name]`)
    );
}

function getIngrsInSection(ingrSection) {
    return ingrSection.querySelectorAll(".ingr");
}

function getRemoveIngrSectionModal() {
    return document.getElementById("modal-remove-ingr-section");
}

function getEditIngrNameInput() {
    return document.getElementById("input-edit-ingr-name");
}
function getEditIngrAmountInput() {
    return document.getElementById("input-edit-ingr-amount");
}

function getEditIngrModal() {
    return document.getElementById("modal-edit-ingr");
}
function getSaveEditIngrBtn() {
    return document.getElementById("btn-save-edit-ingr");
}
