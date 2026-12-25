package studyattachments

import (
	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Form struct {
	Kind string      `json:"kind"`
	File *web.Upload `json:"file"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In(models.AttachmentKinds...)),
		// No SVG or HTML: Show serves the file inline from this origin.
		rule.Field(&f.File, rule.Required, rule.Mimes("pdf", "jpg", "jpeg", "png", "webp"), rule.Max(10240)),
	)
}

func Store(r *web.Request) *web.Response {
	study, err := authorized(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}

	path, err := form.File.Store(r, storage.From(r), "attachments")
	if err != nil {
		return web.Fail(err)
	}
	attachment := models.StudyAttachment{
		StudyID:      study.ID,
		UploadedBy:   &models.CurrentUser(r).ID,
		Kind:         form.Kind,
		OriginalName: crypt.NewEncrypted(form.File.Name),
		Path:         path,
		ContentType:  form.File.ContentType(),
		Size:         form.File.Size,
	}
	if err := model.Create(r, &attachment); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "study.attachment.uploaded", &study); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Form attached.")

	return web.Back()
}

func Show(r *web.Request) *web.Response {
	study, attachment, err := find(r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "study.attachment.viewed", &study); err != nil {
		return web.Fail(err)
	}

	return web.DiskFile(storage.From(r), attachment.Path)
}

func Destroy(r *web.Request) *web.Response {
	study, attachment, err := find(r)
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &attachment); err != nil {
		return web.Fail(err)
	}
	if err := storage.Delete(r, attachment.Path); err != nil {
		return web.Fail(err)
	}
	if err := actions.Audit(r, "study.attachment.deleted", &study); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Attachment removed.")

	return web.Back()
}

func authorized(r *web.Request) (models.Study, error) {
	study, err := model.FromRoute[models.Study](r, "study")
	if err != nil {
		return study, err
	}

	return study, auth.Authorize(r, models.HandleAttachments(&study))
}

func find(r *web.Request) (models.Study, models.StudyAttachment, error) {
	study, err := authorized(r)
	if err != nil {
		return study, models.StudyAttachment{}, err
	}
	attachment, err := model.Query[models.StudyAttachment]().
		WhereEq("study_id", study.ID).
		FromRoute(r, "attachment")

	return study, attachment, err
}
