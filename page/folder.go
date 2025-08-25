package page

import (
	"github.com/kovetskiy/mark/confluence"
	"github.com/kovetskiy/mark/metadata"
	"github.com/reconquest/karma-go"
	"github.com/reconquest/pkg/log"
)

func EnsureFolderAncestry(
	dryRun bool,
	api *confluence.API,
	spaceID string,
	space string,
	folders []string,
) (*confluence.FolderInfo, error) {
	var folderParent *confluence.FolderInfo

	for _, folderTitle := range folders {
		folder, err := api.FindFolder(space, folderTitle)
		if err != nil {
			return nil, err
		}

		if folder == nil {
			log.Warningf(
				nil,
				"folder %q not found in space %q, folder creation via API is not supported",
				folderTitle, space,
			)
			return nil, nil
		}

		log.Debugf(
			nil,
			"folder %q found in space %q with ID %s",
			folderTitle, space, folder.ID,
		)

		folderParent = &confluence.FolderInfo{
			ID:    folder.ID,
			Title: folder.Title,
		}
	}

	return folderParent, nil
}

func CreateFolderAncestry(
	dryRun bool,
	api *confluence.API,
	spaceID string,
	space string,
	folders []string,
) (*confluence.FolderInfo, error) {
	var folderParent *confluence.FolderInfo
	var parentID string

	for _, folderTitle := range folders {
		folder, err := api.FindFolder(space, folderTitle)
		if err != nil {
			return nil, err
		}

		if folder == nil {
			if dryRun {
				log.Infof(
					nil,
					"[dry-run] folder %q would be created in space %q",
					folderTitle, space,
				)
				return nil, nil
			}

			log.Infof(
				nil,
				"creating folder %q in space %q",
				folderTitle, space,
			)

			createdFolder, err := api.CreateFolder(spaceID, folderTitle, parentID)
			if err != nil {
				log.Warningf(
					karma.Format(err, "failed to create folder %q", folderTitle),
					"folder creation failed",
				)
				return nil, err
			}

			log.Infof(
				nil,
				"folder %q created with ID %s",
				folderTitle, createdFolder.ID,
			)

			folderParent = createdFolder
			parentID = createdFolder.ID
		} else {
			log.Debugf(
				nil,
				"folder %q found in space %q with ID %s",
				folderTitle, space, folder.ID,
			)

			folderParent = &confluence.FolderInfo{
				ID:    folder.ID,
				Title: folder.Title,
			}
			parentID = folder.ID
		}
	}

	return folderParent, nil
}

func ResolveFolderParent(
	api *confluence.API,
	meta *metadata.Meta,
) (*confluence.FolderInfo, error) {
	if len(meta.Folders) == 0 {
		return nil, nil
	}

	log.Debugf(
		nil,
		"resolving folder ancestry: %v",
		meta.Folders,
	)

	folderParent, err := CreateFolderAncestry(
		false,
		api,
		meta.Space,
		meta.Space,
		meta.Folders,
	)
	if err != nil {
		return nil, err
	}

	if folderParent == nil {
		log.Warningf(
			nil,
			"folder ancestry could not be resolved, page will not be moved to folder",
		)
		return nil, nil
	}

	log.Debugf(
		nil,
		"folder parent resolved: %s (%s)",
		folderParent.Title, folderParent.ID,
	)

	return folderParent, nil
}
