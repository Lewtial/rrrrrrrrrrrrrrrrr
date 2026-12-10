using System;
using System.Linq;
using UnityEditor;
using UnityEditor.SceneManagement;
using UnityEngine;

namespace KoroAgnes.Editor
{
    internal static class ConfigurarGravedadKoro
    {
        private const string MenuPath = "Tools/Koro Agnes/Activar gravedad en el pecho";
        private const string PhysBoneType = "VRC.SDK3.Dynamics.PhysBone.Components.VRCPhysBone";
        private const string LeftName = "Koro - Gravedad izquierda";
        private const string RightName = "Koro - Gravedad derecha";

        [MenuItem(MenuPath)]
        private static void Install()
        {
            var avatar = Selection.activeGameObject;
            if (!avatar || EditorUtility.IsPersistent(avatar) || !avatar.scene.IsValid() ||
                EditorApplication.isPlayingOrWillChangePlaymode)
            {
                EditorUtility.DisplayDialog("Koro Agnes", "Selecciona el avatar en la jerarquía de Unity, en modo de edición.", "Cerrar");
                return;
            }

            var sdk = TypeCache.GetTypesDerivedFrom<MonoBehaviour>()
                .FirstOrDefault(t => t.FullName == PhysBoneType);
            if (sdk == null)
            {
                EditorUtility.DisplayDialog("Koro Agnes", "Abre el proyecto con el SDK de avatares de VRChat instalado.", "Cerrar");
                return;
            }

            Undo.IncrementCurrentGroup();
            int group = Undo.GetCurrentGroup();
            Undo.SetCurrentGroupName("Configurar gravedad de Koro");
            try
            {
                var left = FindBone(avatar.transform, "左胸1", "左胸先");
                var right = FindBone(avatar.transform, "右胸1", "右胸先");
                ValidateExisting(avatar.transform, sdk, left, LeftName);
                ValidateExisting(avatar.transform, sdk, right, RightName);
                AddChain(avatar.transform, sdk, left, LeftName);
                AddChain(avatar.transform, sdk, right, RightName);
                Undo.CollapseUndoOperations(group);
                EditorSceneManager.MarkSceneDirty(avatar.scene);
                EditorUtility.DisplayDialog("Koro Agnes", "Se configuraron las dos cadenas con Gravity 0.25. Puedes revisarlas en los dos objetos Gravedad de Koro, debajo del avatar.", "Aceptar");
            }
            catch (Exception ex)
            {
                Undo.RevertAllDownToGroup(group);
                EditorUtility.DisplayDialog("Koro Agnes", ex.Message, "Cerrar");
            }
        }

        private static Transform FindBone(Transform avatar, string rootName, string endName)
        {
            var matches = avatar.GetComponentsInChildren<Transform>(true)
                .Where(t => t.name == rootName && t.parent && t.parent.name == "Chest" &&
                    t.childCount == 1 && t.GetChild(0).name == endName).ToArray();
            if (matches.Length != 1)
                throw new InvalidOperationException("Selecciona la raíz de Koro con el esqueleto importado completo. Revisa que Optimize Game Objects esté desactivado.");
            return matches[0];
        }

        private static void ValidateExisting(Transform avatar, Type sdk, Transform bone, string objectName)
        {
            var owned = avatar.Find(objectName);
            if (owned != null && (owned.GetComponents(sdk).Length != 1 ||
                RootOf(owned.GetComponent(sdk)) != bone))
                throw new InvalidOperationException("Ya existe un objeto llamado " + objectName + " con otra configuración.");

            var existing = avatar.GetComponentsInChildren(sdk, true);
            if (existing.Any(c => c.transform != owned && RootOf(c) == bone))
                throw new InvalidOperationException("Ya existe un PhysBone asignado a esa cadena. Revísalo en el Inspector antes de añadir otro.");
        }

        private static Transform RootOf(Component component)
        {
            var root = new SerializedObject(component).FindProperty("rootTransform");
            return root?.objectReferenceValue as Transform ?? component.transform;
        }

        private static void AddChain(Transform avatar, Type sdk, Transform bone, string objectName)
        {
            var holder = avatar.Find(objectName);
            Component component;
            if (holder != null)
            {
                component = holder.GetComponent(sdk);
                Undo.RecordObject(component, "Ajustar gravedad de Koro");
            }
            else
            {
                var child = new GameObject(objectName);
                Undo.RegisterCreatedObjectUndo(child, "Crear cadena de gravedad");
                Undo.SetTransformParent(child.transform, avatar, "Colocar cadena en Koro");
                child.transform.localPosition = Vector3.zero;
                child.transform.localRotation = Quaternion.identity;
                child.transform.localScale = Vector3.one;
                component = Undo.AddComponent(child, sdk);
            }

            var serialized = new SerializedObject(component);
            Require(serialized, "rootTransform").objectReferenceValue = bone;
            EnumField(serialized, "integrationType", 1);
            Value(serialized, "pull", 0.14f);
            Value(serialized, "spring", 0.68f);
            Value(serialized, "stiffness", 0.14f);
            Value(serialized, "gravity", 0.25f);
            Value(serialized, "gravityFalloff", 1f);
            EnumField(serialized, "immobileType", 0);
            Value(serialized, "immobile", 0.60f);
            EnumField(serialized, "limitType", 1);
            Value(serialized, "maxAngleX", 16f);
            Value(serialized, "maxAngleZ", 18f);
            Value(serialized, "radius", 0f);
            EnumField(serialized, "allowGrabbing", 0);
            EnumField(serialized, "allowPosing", 0);
            Value(serialized, "stretchMotion", 0f);
            Value(serialized, "maxStretch", 0f);
            Value(serialized, "maxSquish", 0f);
            serialized.ApplyModifiedProperties();
            PrefabUtility.RecordPrefabInstancePropertyModifications(component);
        }

        private static SerializedProperty Require(SerializedObject obj, string name)
        {
            var property = obj.FindProperty(name);
            if (property == null)
                throw new InvalidOperationException("El SDK instalado no expone el ajuste PhysBone " + name + ".");
            return property;
        }

        private static void Value(SerializedObject obj, string name, float value) =>
            Require(obj, name).floatValue = value;

        private static void EnumField(SerializedObject obj, string name, int value)
        {
            var property = Require(obj, name);
            if (property.propertyType == SerializedPropertyType.Enum)
                property.enumValueIndex = value;
            else if (property.propertyType == SerializedPropertyType.Boolean)
                property.boolValue = value != 0;
            else
                property.intValue = value;
        }
    }
}
