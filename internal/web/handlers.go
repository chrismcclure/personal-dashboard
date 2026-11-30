package web

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"personal-dashboard/internal/csrf"
	"personal-dashboard/internal/store"
	"personal-dashboard/internal/widget"
	"personal-dashboard/ui"
)

// favicon serves the brand icon file and does not redirect.
// Implements: CORE-015, UI-014
// Spec: docs/specs/dashboard-design.md
func (h *Handler) favicon(w http.ResponseWriter, r *http.Request) {
	h.brand(w, r)
}

// health reports whether the database accepts a ping.
// Implements: CORE-004
// Spec: docs/specs/0001-dashboard-foundation.md
func (h *Handler) health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	if h.Ping == nil || h.Ping(r.Context()) != nil {
		h.logger().Error("database ping failed")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte("unavailable\n"))
		return
	}
	_, _ = w.Write([]byte("ok\n"))
}

// dashboard lists the widgets stored in PostgreSQL.
func (h *Handler) dashboard(w http.ResponseWriter, r *http.Request) {
	items, err := h.Store.List(r.Context())
	if err != nil {
		h.serverError(w, r, err)
		return
	}
	h.render(w, r, http.StatusOK, ui.DashboardPage(csrf.Token(r.Context()), items, h.asOf()))
}

// newWidget lists registered types.
// Implements: WIDGET-001
// Spec: docs/specs/0001-dashboard-foundation.md
func (h *Handler) newWidget(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, http.StatusOK, ui.NewWidgetPage(csrf.Token(r.Context())))
}

// newWidgetForm renders a registered type's create form and rejects an unknown type.
// Implements: WIDGET-001, CORE-006
// Spec: docs/specs/0001-dashboard-foundation.md
func (h *Handler) newWidgetForm(w http.ResponseWriter, r *http.Request) {
	presenter, ok := widget.Lookup(r.PathValue("type"))
	if !ok {
		h.pageNotFound(w, r)
		return
	}
	h.widgetForm(w, r, http.StatusOK, presenter, "New "+presenter.Name(), "/widgets", "/widgets/new", true, nil, nil)
}

// createWidget stores a validated widget and redirects to its detail page.
// Implements: CORE-005, WIDGET-004
// Spec: docs/specs/0001-dashboard-foundation.md
func (h *Handler) createWidget(w http.ResponseWriter, r *http.Request) {
	presenter, ok := widget.Lookup(strings.TrimSpace(r.PostFormValue("type")))
	if !ok {
		h.render(w, r, http.StatusUnprocessableEntity, ui.ErrorPage(csrf.Token(r.Context()), "Widget type not found", "That widget type was not found."))
		return
	}
	title, data, errs := presenter.Validate(r.PostForm, nil, h.asOf())
	if len(errs) > 0 {
		h.widgetForm(w, r, http.StatusUnprocessableEntity, presenter, "New "+presenter.Name(), "/widgets", "/widgets/new", true, nil, errs)
		return
	}
	created, err := h.Store.Create(r.Context(), widget.Instance{Type: presenter.ID(), Title: title, Data: data})
	if err != nil {
		h.serverError(w, r, err)
		return
	}
	h.logger().Info("widget created", "id", created.ID, "type", created.Type)
	h.redirect(w, r, "/widgets/"+created.ID)
}

// detail renders the module's detail page for one widget.
// Implements: WIDGET-004, BD-012
// Spec: docs/specs/0002-burndown.md
func (h *Handler) detail(w http.ResponseWriter, r *http.Request) {
	item, ok := h.loadWidget(w, r)
	if !ok {
		return
	}
	token := csrf.Token(r.Context())
	if presenter, ok := widget.Lookup(item.Type); ok {
		h.render(w, r, http.StatusOK, presenter.Detail(token, item, h.asOf()))
		return
	}
	h.render(w, r, http.StatusOK, ui.UnsupportedDetail(token, item))
}

// editForm opens the module form and refuses a type that is no longer registered.
// Implements: WIDGET-003
// Spec: docs/specs/0001-dashboard-foundation.md
func (h *Handler) editForm(w http.ResponseWriter, r *http.Request) {
	item, ok := h.loadWidget(w, r)
	if !ok {
		return
	}
	presenter, ok := widget.Lookup(item.Type)
	if !ok {
		h.render(w, r, http.StatusBadRequest, ui.UnavailableEdit(csrf.Token(r.Context()), item))
		return
	}
	h.widgetForm(w, r, http.StatusOK, presenter, "Edit "+presenter.Name(), "/widgets/"+item.ID, "/widgets/"+item.ID, false, &item, nil)
}

// updateWidget applies a validated edit and redirects to the detail page.
// Implements: CORE-005, BD-012
// Spec: docs/specs/0002-burndown.md
func (h *Handler) updateWidget(w http.ResponseWriter, r *http.Request) {
	item, ok := h.loadWidget(w, r)
	if !ok {
		return
	}
	presenter, found := widget.Lookup(item.Type)
	if !found {
		h.render(w, r, http.StatusBadRequest, ui.UnavailableEdit(csrf.Token(r.Context()), item))
		return
	}
	title, data, errs := presenter.Validate(r.PostForm, item.Data, h.asOf())
	if len(errs) > 0 {
		h.widgetForm(w, r, http.StatusUnprocessableEntity, presenter, "Edit "+presenter.Name(), "/widgets/"+item.ID, "/widgets/"+item.ID, false, &item, errs)
		return
	}
	updated, err := h.Store.Update(r.Context(), widget.Instance{
		ID:    item.ID,
		Type:  item.Type,
		Title: title,
		Data:  data,
	})
	if errors.Is(err, store.ErrNotFound) {
		h.widgetNotFound(w, r)
		return
	}
	if err != nil {
		h.serverError(w, r, err)
		return
	}
	h.logger().Info("widget updated", "id", updated.ID, "type", updated.Type)
	h.redirect(w, r, "/widgets/"+updated.ID)
}

// deleteConfirm shows the confirmation page and does not delete the widget.
// Implements: CORE-007
// Spec: docs/specs/0001-dashboard-foundation.md
func (h *Handler) deleteConfirm(w http.ResponseWriter, r *http.Request) {
	item, ok := h.loadWidget(w, r)
	if !ok {
		return
	}
	h.render(w, r, http.StatusOK, ui.DeletePage(csrf.Token(r.Context()), item, false))
}

// deleteWidget removes the widget only when the submission confirms it.
// Implements: CORE-007
// Spec: docs/specs/0001-dashboard-foundation.md
func (h *Handler) deleteWidget(w http.ResponseWriter, r *http.Request) {
	item, ok := h.loadWidget(w, r)
	if !ok {
		return
	}
	if r.PostFormValue("confirm") != "yes" {
		h.render(w, r, http.StatusBadRequest, ui.DeletePage(csrf.Token(r.Context()), item, true))
		return
	}
	if err := h.Store.Delete(r.Context(), item.ID); errors.Is(err, store.ErrNotFound) {
		h.widgetNotFound(w, r)
		return
	} else if err != nil {
		h.serverError(w, r, err)
		return
	}
	h.logger().Info("widget deleted", "id", item.ID, "type", item.Type)
	h.redirect(w, r, "/")
}

// widgetForm renders the module form. An HTMX validation response is the form alone.
// Implements: CORE-010
// Spec: docs/specs/0001-dashboard-foundation.md
func (h *Handler) widgetForm(w http.ResponseWriter, r *http.Request, status int, presenter widget.Presenter, heading, action, cancel string, includeType bool, existing *widget.Instance, errs []widget.FieldError) {
	view := widget.FormView{
		Token: csrf.Token(r.Context()), Action: action, Cancel: cancel, IncludeType: includeType,
		Submitted: r.PostForm, Errors: errs,
	}
	if existing != nil {
		view.Title = existing.Title
		view.Existing = existing.Data
	}
	if r.Header.Get("HX-Request") != "true" {
		view.Heading = heading
	}
	h.render(w, r, status, presenter.Form(view))
}

func (h *Handler) asOf() time.Time {
	loc := h.Location
	if loc == nil {
		loc = time.UTC
	}
	now := time.Now()
	if h.Now != nil {
		now = h.Now()
	}
	return now.In(loc)
}

func (h *Handler) loadWidget(w http.ResponseWriter, r *http.Request) (widget.Instance, bool) {
	id, ok := store.ParseID(r.PathValue("id"))
	if !ok {
		h.widgetNotFound(w, r)
		return widget.Instance{}, false
	}
	item, err := h.Store.Get(r.Context(), id)
	if errors.Is(err, store.ErrNotFound) {
		h.widgetNotFound(w, r)
		return widget.Instance{}, false
	}
	if err != nil {
		h.serverError(w, r, err)
		return widget.Instance{}, false
	}
	return item, true
}
