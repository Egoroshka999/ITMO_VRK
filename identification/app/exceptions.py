class FaceIdError(Exception):
    pass


class InvalidImageError(FaceIdError):
    pass


class ImageTooLargeError(FaceIdError):
    pass


class NoFaceFoundError(FaceIdError):
    pass


class MultipleFacesFoundError(FaceIdError):
    pass


class NotFoundError(FaceIdError):
    pass
