package me.falix.rubimod.item.charge;

import com.mojang.serialization.Codec;
import com.mojang.serialization.codecs.RecordCodecBuilder;
import io.netty.buffer.ByteBuf;
import net.minecraft.ChatFormatting;
import net.minecraft.network.chat.Component;
import net.minecraft.network.codec.ByteBufCodecs;
import net.minecraft.network.codec.StreamCodec;
import net.minecraft.world.item.ItemStack;
import net.minecraft.world.level.Level;

import java.util.function.Consumer;

/**
 * Charge stored on a Ruby tool (item data component).
 *
 * <p>Decay is lazy: the component stores the amount and the world time it was
 * last written, and every read subtracts what has faded since. That way a tool
 * sitting in a chest keeps fading without being ticked.
 */
public record RubyCharge(int amount, long updatedAt) {

    // ---- Tuning (proposed values; adjust freely) ----
    /** Maximum charge a Ruby tool holds. */
    public static final int CAPACITY = 1000;
    /** Game ticks per unit of charge lost. 10 = 2 units/s, so a full tool fades in ~8 min 20 s. */
    public static final int TICKS_PER_DECAY = 10;

    public static final Codec<RubyCharge> CODEC = RecordCodecBuilder.create(instance -> instance.group(
            Codec.INT.fieldOf("amount").forGetter(RubyCharge::amount),
            Codec.LONG.fieldOf("updated_at").forGetter(RubyCharge::updatedAt)
    ).apply(instance, RubyCharge::new));

    public static final StreamCodec<ByteBuf, RubyCharge> STREAM_CODEC = StreamCodec.composite(
            ByteBufCodecs.VAR_INT, RubyCharge::amount,
            ByteBufCodecs.VAR_LONG, RubyCharge::updatedAt,
            RubyCharge::new);

    /** Current charge after decay. */
    public static int get(ItemStack stack, Level level) {
        RubyCharge charge = stack.get(ModDataComponents.RUBY_CHARGE);
        if (charge == null) {
            return 0;
        }
        long faded = Math.max(0, level.getGameTime() - charge.updatedAt) / TICKS_PER_DECAY;
        return (int) Math.max(0, charge.amount - faded);
    }

    /** Stores a new amount, keeping partial decay progress so frequent writes don't skip decay. */
    public static void set(ItemStack stack, Level level, int amount) {
        amount = Math.max(0, Math.min(CAPACITY, amount));
        if (amount == 0) {
            stack.remove(ModDataComponents.RUBY_CHARGE);
            return;
        }
        long now = level.getGameTime();
        RubyCharge old = stack.get(ModDataComponents.RUBY_CHARGE);
        long updatedAt = old == null ? now : now - Math.max(0, now - old.updatedAt) % TICKS_PER_DECAY;
        stack.set(ModDataComponents.RUBY_CHARGE, new RubyCharge(amount, updatedAt));
    }

    /** Adds charge up to capacity. Returns the new amount. */
    public static int add(ItemStack stack, Level level, int amount) {
        int next = Math.min(CAPACITY, get(stack, level) + Math.max(0, amount));
        set(stack, level, next);
        return next;
    }

    /** Spends {@code cost} if available. */
    public static boolean trySpend(ItemStack stack, Level level, int cost) {
        int current = get(stack, level);
        if (current < cost) {
            return false;
        }
        set(stack, level, current - cost);
        return true;
    }

    /** Tooltip line. Shows the stored value (refreshed on the server every second while carried). */
    public static void appendTooltip(ItemStack stack, Consumer<Component> tooltip) {
        RubyCharge charge = stack.get(ModDataComponents.RUBY_CHARGE);
        int amount = charge == null ? 0 : charge.amount;
        tooltip.accept(Component.translatable("tooltip.rubi-mod.charge", amount, CAPACITY)
                .withStyle(amount > 0 ? ChatFormatting.RED : ChatFormatting.DARK_GRAY));
    }
}
